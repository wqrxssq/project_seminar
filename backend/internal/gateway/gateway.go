// Package gateway is the composition root of api-gateway. Run is the only
// exported entry point; everything else stays in internal/.
package gateway

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/caarlos0/env/v11"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/contentgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/httpapi"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
)

const Name = "api-gateway"

type Config struct {
	ListenAddr      string `env:"LISTEN_ADDR"        envDefault:":8080"`
	ContentGRPCAddr string `env:"CONTENT_GRPC_ADDR,required"`
	JWTPublicKey    string `env:"JWT_PUBLIC_KEY,required"`
}

func Run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	conn, err := grpcx.Dial(cfg.ContentGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	pub, err := accesstoken.ParsePublicKey([]byte(cfg.JWTPublicKey))
	if err != nil {
		return err
	}

	api := httpapi.NewServer(contentgrpc.New(conn))
	return httpserver.Run(ctx, logger, httpserver.Config{
		Service: Name,
		Addr:    cfg.ListenAddr,
		Routes:  httpapi.NewHandler(api, accesstoken.NewParser(pub), logger),
		Wrap:    httpapi.JSONErrors,
	})
}
