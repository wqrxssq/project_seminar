// Package identity is the composition root of the identity service. Run is
// the only exported entry point; everything else stays in internal/.
package identity

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/caarlos0/env/v11"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/tokensigner"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
)

const Name = "identity"

type Config struct {
	ListenAddr     string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	JWTPrivateKey  string `env:"JWT_PRIVATE_KEY,required"`
}

func Run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	priv, err := accesstoken.ParsePrivateKey([]byte(cfg.JWTPrivateKey))
	if err != nil {
		return err
	}

	issue := app.NewIssueAccessToken(tokensigner.New(accesstoken.NewSigner(priv)))
	grpcAPI := grpcserver.NewServer(issue, logger)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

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
