// Package content is the composition root of the content service. Run is
// the only exported entry point; everything else stays in internal/.
package content

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/caarlos0/env/v11"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/httpapi"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

const Name = "content"

type Config struct {
	ListenAddr  string `env:"LISTEN_ADDR"  envDefault:":8080"`
	DatabaseURL string `env:"DATABASE_URL,required"`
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
	api := httpapi.NewServer(app.NewListStories(repo), app.NewGetStory(repo))

	return httpserver.Run(ctx, logger, httpserver.Config{
		Service: Name,
		Addr:    cfg.ListenAddr,
		Routes:  httpapi.NewHandler(api, logger),
	})
}
