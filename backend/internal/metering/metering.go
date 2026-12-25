// Package metering is the composition root of the metering service. Run is
// the only exported entry point; everything else stays in internal/.
package metering

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/adapters/ids"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/adapters/mediagrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/adapters/membershipgrpc"
	meteringnats "github.com/wqrxssq/project_seminar/backend/internal/metering/internal/adapters/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/riverx"
)

const Name = "metering"

type Config struct {
	ListenAddr         string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr     string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	DatabaseURL        string `env:"DATABASE_URL,required"`
	MembershipGRPCAddr string `env:"MEMBERSHIP_GRPC_ADDR,required"`
	MediaGRPCAddr      string `env:"MEDIA_GRPC_ADDR,required"`
	NATSURL            string `env:"NATS_URL,required"`
	NATSStreamReplicas int    `env:"NATS_STREAM_REPLICAS" envDefault:"1"`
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

	membershipConn, err := grpcx.Dial(cfg.MembershipGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = membershipConn.Close() }()

	mediaConn, err := grpcx.Dial(cfg.MediaGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = mediaConn.Close() }()

	store := postgres.NewRepository(pool)
	members := membershipgrpc.New(membershipConn)
	media := mediagrpc.New(mediaConn)
	tx := pg.NewTxManager(pool)
	outboxStore := outbox.NewStore(pool)
	events := postgres.NewEvents(outboxStore)
	grpcAPI := grpcserver.NewServer(
		app.NewListMeters(store, members),
		app.NewCreateMeter(store, members, ids.New(), tx, events),
		app.NewListReadings(store, members),
		app.NewGetReading(store, members),
		app.NewPutReading(store, members, media, tx, events),
		logger,
	)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go runEvents(runCtx, logger, cfg, pool, store, tx, events, outboxStore)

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

func runEvents(
	ctx context.Context,
	logger *slog.Logger,
	cfg Config,
	pool *pgxpool.Pool,
	store *postgres.Repository,
	tx *pg.TxManager,
	events *postgres.Events,
	outboxStore *outbox.Store,
) {
	box := inbox.NewStore(pool, tx)
	commit := app.NewCommitPhoto(store, tx, events)
	for {
		err := startEvents(ctx, logger, cfg, pool, outboxStore, box, commit)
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

func startEvents(
	ctx context.Context,
	logger *slog.Logger,
	cfg Config,
	pool *pgxpool.Pool,
	store *outbox.Store,
	box *inbox.Store,
	commit *app.CommitPhoto,
) error {
	bus, err := natsx.Connect(ctx, cfg.NATSURL, Name)
	if err != nil {
		return err
	}
	defer bus.Close()

	if err := bus.EnsureStreams(ctx, cfg.NATSStreamReplicas); err != nil {
		return err
	}

	client, err := riverx.NewOutbox(pool, store, bus)
	if err != nil {
		return err
	}
	store.SetClient(client)
	if err := client.Start(ctx); err != nil {
		return fmt.Errorf("start river: %w", err)
	}
	defer func() {
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		_ = client.Stop(stopCtx)
	}()

	stop, err := meteringnats.ConsumeObjects(ctx, bus, box, commit, logger)
	if err != nil {
		return err
	}
	defer stop()

	logger.InfoContext(ctx, "event pipeline started")
	<-ctx.Done()
	return nil
}
