// Package history is the composition root of the history service. Run is
// the only exported entry point; everything else stays in internal/.
package history

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/adapters/billinggrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/adapters/clock"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/adapters/ids"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/adapters/membershipgrpc"
	historynats "github.com/wqrxssq/project_seminar/backend/internal/history/internal/adapters/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
)

const Name = "history"

type Config struct {
	ListenAddr         string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr     string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	DatabaseURL        string `env:"DATABASE_URL,required"`
	MembershipGRPCAddr string `env:"MEMBERSHIP_GRPC_ADDR,required"`
	BillingGRPCAddr    string `env:"BILLING_GRPC_ADDR,required"`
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

	billingConn, err := grpcx.Dial(cfg.BillingGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = billingConn.Close() }()

	store := postgres.NewRepository(pool)
	tx := pg.NewTxManager(pool)
	grpcAPI := grpcserver.NewServer(
		app.NewListHistory(store, membershipgrpc.New(membershipConn), billinggrpc.New(billingConn)),
		logger,
	)
	feed := app.NewInbox(store, ids.New(), clock.New(), tx)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go runEvents(runCtx, logger, cfg, pool, tx, feed)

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

func runEvents(ctx context.Context, logger *slog.Logger, cfg Config, pool *pgxpool.Pool, tx *pg.TxManager, feed *app.Inbox) {
	box := inbox.NewStore(pool, tx)
	for {
		err := startEvents(ctx, logger, cfg, box, feed)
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

func startEvents(ctx context.Context, logger *slog.Logger, cfg Config, box *inbox.Store, feed *app.Inbox) error {
	bus, err := natsx.Connect(ctx, cfg.NATSURL, Name)
	if err != nil {
		return err
	}
	defer bus.Close()

	if err := bus.EnsureStreams(ctx, cfg.NATSStreamReplicas); err != nil {
		return err
	}

	stop, err := historynats.ConsumeFacts(ctx, bus, box, feed, logger)
	if err != nil {
		return err
	}
	defer stop()

	logger.InfoContext(ctx, "event pipeline started")
	<-ctx.Done()
	return nil
}
