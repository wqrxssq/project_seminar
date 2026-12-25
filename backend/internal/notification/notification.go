// Package notification is the composition root of the notification service.
// Run is the only exported entry point; everything else stays in internal/.
package notification

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/apns"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/clock"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/fcm"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/identitygrpc"
	notificationnats "github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/pushfake"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/pushlive"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/stubdebug"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
)

const Name = "notification"

type Config struct {
	ListenAddr         string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr     string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	DatabaseURL        string `env:"DATABASE_URL,required"`
	IdentityGRPCAddr   string `env:"IDENTITY_GRPC_ADDR,required"`
	NATSURL            string `env:"NATS_URL,required"`
	NATSStreamReplicas int    `env:"NATS_STREAM_REPLICAS" envDefault:"1"`
	PushAdapter        string `env:"PUSH_ADAPTER" envDefault:"fake"`
	StubDebug          bool   `env:"NOTIFICATION_STUB_DEBUG" envDefault:"false"`
	APNSKeyID          string `env:"APNS_KEY_ID"`
	APNSTeamID         string `env:"APNS_TEAM_ID"`
	APNSBundleID       string `env:"APNS_BUNDLE_ID"`
	APNSPrivateKey     string `env:"APNS_PRIVATE_KEY"`
	FCMCredentialsJSON string `env:"FCM_CREDENTIALS_JSON"`
}

var _ app.TxManager = (*pg.TxManager)(nil)

func Run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	if err := profile.Check(); err != nil {
		return fmt.Errorf("config: %w", err)
	}

	pool, err := pg.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	identityConn, err := grpcx.Dial(cfg.IdentityGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = identityConn.Close() }()

	sender, err := pushSender(ctx, cfg, logger)
	if err != nil {
		return err
	}

	store := postgres.NewRepository(pool)
	devices := identitygrpc.New(identityConn)
	tx := pg.NewTxManager(pool)
	clk := clock.New()
	deliver := app.NewDeliverTaskDue(store, devices, sender, clk, tx)
	grpcAPI := grpcserver.NewServer(
		app.NewGetPreferences(store),
		app.NewUpdatePreferences(store, tx),
		logger,
	)

	var routes http.Handler
	if cfg.StubDebug {
		routes = stubdebug.New(clk, store)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go runEvents(runCtx, logger, cfg, pool, deliver)

	errCh := make(chan error, 2)
	go func() {
		errCh <- grpcx.Run(runCtx, logger, grpcx.Config{
			Addr:     cfg.GRPCListenAddr,
			Register: grpcserver.Bind(grpcAPI),
		})
	}()
	if err := grpcx.WaitReady(runCtx, cfg.GRPCListenAddr); err != nil {
		cancel()
		if runErr := <-errCh; runErr != nil {
			return runErr
		}
		return err
	}

	go func() {
		errCh <- httpserver.Run(runCtx, logger, httpserver.Config{
			Service: Name,
			Addr:    cfg.ListenAddr,
			Routes:  routes,
		})
	}()

	select {
	case err := <-errCh:
		cancel()
		other := <-errCh
		if err != nil {
			return err
		}
		return other
	case <-ctx.Done():
		cancel()
		err1 := <-errCh
		err2 := <-errCh
		if err1 != nil {
			return err1
		}
		return err2
	}
}

func pushSender(ctx context.Context, cfg Config, logger *slog.Logger) (app.PushSender, error) {
	switch cfg.PushAdapter {
	case "fake", "":
		return pushfake.New(logger), nil
	case "live":
		android, err := fcm.New(ctx, fcm.Config{CredentialsJSON: cfg.FCMCredentialsJSON})
		if err != nil {
			return nil, err
		}
		return pushlive.New(apns.New(apns.Config{
			KeyID: cfg.APNSKeyID, TeamID: cfg.APNSTeamID, BundleID: cfg.APNSBundleID, PrivateKey: cfg.APNSPrivateKey,
		}), android), nil
	default:
		return nil, fmt.Errorf("unknown PUSH_ADAPTER %q", cfg.PushAdapter)
	}
}

func runEvents(ctx context.Context, logger *slog.Logger, cfg Config, pool *pgxpool.Pool, deliver *app.DeliverTaskDue) {
	tx := pg.NewTxManager(pool)
	box := inbox.NewStore(pool, tx)
	for {
		err := startEvents(ctx, logger, cfg, box, deliver)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			logger.ErrorContext(ctx, "event pipeline retry", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func startEvents(ctx context.Context, logger *slog.Logger, cfg Config, box *inbox.Store, deliver *app.DeliverTaskDue) error {
	bus, err := natsx.Connect(ctx, cfg.NATSURL, Name)
	if err != nil {
		return err
	}
	defer bus.Close()

	if err := bus.EnsureStreams(ctx, cfg.NATSStreamReplicas); err != nil {
		return err
	}

	stop, err := notificationnats.ConsumeDue(ctx, bus, box, deliver, logger)
	if err != nil {
		return err
	}
	defer stop()

	logger.InfoContext(ctx, "event pipeline started")
	<-ctx.Done()
	return nil
}
