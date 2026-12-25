// Package content is the composition root of the content service. Run is
// the only exported entry point; everything else stays in internal/.
package content

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/grpcserver"
	contentnats "github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/riverx"
)

const Name = "content"

type Config struct {
	ListenAddr         string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr     string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	DatabaseURL        string `env:"DATABASE_URL,required"`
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

	repo := postgres.NewRepository(pool)
	grpcAPI := grpcserver.NewServer(app.NewListStories(repo), app.NewGetStory(repo), logger)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go runEvents(runCtx, logger, cfg, pool, repo)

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

// runEvents waits until migrations exist, then starts River, announces the
// deck, and consumes the example event. HTTP /ping stays up meanwhile:
// compose starts the process before `make migrate`.
func runEvents(ctx context.Context, logger *slog.Logger, cfg Config, pool *pgxpool.Pool, repo *postgres.Repository) {
	tx := pg.NewTxManager(pool)
	store := outbox.NewStore(pool)
	box := inbox.NewStore(pool, tx)
	announce := app.NewAnnounceDeck(repo, tx, postgres.NewAnnouncer(pool, store))

	for {
		err := startEvents(ctx, logger, cfg, pool, store, box, announce)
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
	announce *app.AnnounceDeck,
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

	if err := announce.Handle(ctx); err != nil {
		return err
	}

	stop, err := contentnats.ConsumeDeckReady(ctx, bus, box, logger)
	if err != nil {
		return err
	}
	defer stop()

	logger.InfoContext(ctx, "event pipeline started")
	<-ctx.Done()
	return nil
}
