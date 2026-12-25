// Package calendar is the composition root of the calendar service. Run is
// the only exported entry point; everything else stays in internal/.
package calendar

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/clock"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/ids"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/membershipgrpc"
	calendarnats "github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/passportgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/stubdebug"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/riverx"
)

const Name = "calendar"

type Config struct {
	ListenAddr         string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr     string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	DatabaseURL        string `env:"DATABASE_URL,required"`
	MembershipGRPCAddr string `env:"MEMBERSHIP_GRPC_ADDR,required"`
	PassportGRPCAddr   string `env:"PASSPORT_GRPC_ADDR,required"`
	NATSURL            string `env:"NATS_URL,required"`
	NATSStreamReplicas int    `env:"NATS_STREAM_REPLICAS" envDefault:"1"`
	StubDebug          bool   `env:"CALENDAR_STUB_DEBUG" envDefault:"false"`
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

	passportConn, err := grpcx.Dial(cfg.PassportGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = passportConn.Close() }()

	store := postgres.NewRepository(pool)
	members := membershipgrpc.New(membershipConn)
	apartments := passportgrpc.New(passportConn)
	tx := pg.NewTxManager(pool)
	clk := clock.New()
	idgen := ids.New()
	outboxStore := outbox.NewStore(pool)
	events := postgres.NewEvents(outboxStore)
	inboxUC := app.NewInbox(store, idgen, clk, tx)
	sweep := app.NewSweep(store, apartments, idgen, clk, tx)
	due := app.NewRequestDue(store, members, events, clk, tx)
	grpcAPI := grpcserver.NewServer(
		app.NewListTasks(store, members, apartments, idgen, clk, tx),
		app.NewCreateMaintenanceTask(store, members, apartments, idgen, tx),
		app.NewCompleteMaintenanceTask(store, members, apartments, events, tx),
		logger,
	)

	var routes http.Handler
	if cfg.StubDebug {
		routes = stubdebug.New(clk, inboxUC, sweep, due)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go runEvents(runCtx, logger, cfg, pool, inboxUC, sweep, due, outboxStore)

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

func runEvents(
	ctx context.Context,
	logger *slog.Logger,
	cfg Config,
	pool *pgxpool.Pool,
	inboxUC *app.Inbox,
	sweep *app.Sweep,
	due *app.RequestDue,
	outboxStore *outbox.Store,
) {
	tx := pg.NewTxManager(pool)
	box := inbox.NewStore(pool, tx)
	for {
		err := startEvents(ctx, logger, cfg, pool, outboxStore, box, inboxUC, sweep, due)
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
	inboxUC *app.Inbox,
	sweep *app.Sweep,
	due *app.RequestDue,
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

	stop, err := calendarnats.ConsumeFacts(ctx, bus, box, inboxUC, logger)
	if err != nil {
		return err
	}
	defer stop()

	go runDueWorker(ctx, logger, sweep, due)

	logger.InfoContext(ctx, "event pipeline started")
	<-ctx.Done()
	return nil
}

func runDueWorker(ctx context.Context, logger *slog.Logger, sweep *app.Sweep, due *app.RequestDue) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	run := func() {
		if err := sweep.Handle(ctx); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "calendar sweep failed", "err", err)
		}
		if err := due.Handle(ctx); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "calendar due failed", "err", err)
		}
	}
	run()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			run()
		}
	}
}
