// Package membership is the composition root of the membership service. Run is
// the only exported entry point; everything else stays in internal/.
package membership

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/caarlos0/env/v11"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/billinggrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/clock"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/codes"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/stubdebug"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
)

const Name = "membership"

type Config struct {
	ListenAddr      string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr  string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	DatabaseURL     string `env:"DATABASE_URL,required"`
	BillingGRPCAddr string `env:"BILLING_GRPC_ADDR,required"`
	StubDebug       bool   `env:"MEMBERSHIP_STUB_DEBUG" envDefault:"false"`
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

	billingConn, err := grpcx.Dial(cfg.BillingGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = billingConn.Close() }()

	store := postgres.NewRepository(pool)
	tx := pg.NewTxManager(pool)
	premium := billinggrpc.New(billingConn)
	now := clock.System{}
	grpcAPI := grpcserver.NewServer(
		app.NewClaimOwner(store, tx),
		app.NewAuthorize(store),
		app.NewListUserApartments(store),
		app.NewListMembers(store),
		app.NewCreateInvite(store, tx, premium, now, codes.New()),
		app.NewAcceptInvite(store, tx, premium, now),
		app.NewPreviewInvite(store, now),
		app.NewTransferOwnership(store, tx),
		app.NewRemoveMember(store, tx),
		app.NewCloseTenantSide(store, tx),
		logger,
	)

	var routes http.Handler
	if cfg.StubDebug {
		routes = stubdebug.New(store, store)
	}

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
