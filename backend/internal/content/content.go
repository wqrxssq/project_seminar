// Package content is the composition root of the content service. Run is
// the only exported entry point; everything else stays in internal/.
package content

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/caarlos0/env/v11"
	"google.golang.org/grpc"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/httpapi"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

const Name = "content"

type Config struct {
	ListenAddr     string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	DatabaseURL    string `env:"DATABASE_URL,required"`
}

func Run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	pool, err := pg.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	repo := postgres.NewRepository(pool)
	list := app.NewListStories(repo)
	get := app.NewGetStory(repo)
	httpAPI := httpapi.NewServer(list, get)
	grpcAPI := grpcserver.NewServer(list, get, logger)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 2)
	go func() {
		errCh <- grpcx.Run(runCtx, logger, grpcx.Config{
			Addr: cfg.GRPCListenAddr,
			Register: func(s *grpc.Server) {
				grpcserver.Register(s, grpcAPI)
			},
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
			Routes:  httpapi.NewHandler(httpAPI, logger),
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
