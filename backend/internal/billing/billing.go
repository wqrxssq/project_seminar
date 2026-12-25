// Package billing is the composition root of the billing service. Run is
// the only exported entry point; everything else stays in internal/.
package billing

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/caarlos0/env/v11"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/appstore"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/clock"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/googleplay"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/membershipgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/storefake"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/storerouter"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

const Name = "billing"

type Config struct {
	ListenAddr         string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr     string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	DatabaseURL        string `env:"DATABASE_URL,required"`
	MembershipGRPCAddr string `env:"MEMBERSHIP_GRPC_ADDR,required"`
	StoreAdapter       string `env:"STORE_ADAPTER" envDefault:"fake"`
	AppStoreToken      string `env:"APP_STORE_BEARER_TOKEN"`
	AppStoreSandbox    bool   `env:"APP_STORE_SANDBOX" envDefault:"true"`
	GooglePlayPackage  string `env:"GOOGLE_PLAY_PACKAGE"`
	GooglePlayToken    string `env:"GOOGLE_PLAY_ACCESS_TOKEN"`
}

var _ app.TxManager = (*pg.TxManager)(nil)

func Run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	verifier, err := storeVerifier(cfg)
	if err != nil {
		return err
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

	store := postgres.NewRepository(pool)
	tx := pg.NewTxManager(pool)
	members := membershipgrpc.New(membershipConn)
	now := clock.System{}
	grpcAPI := grpcserver.NewServer(
		app.NewGetEntitlement(store, now),
		app.NewSubmitPurchase(store, tx, verifier, members, now),
		app.NewApartmentLimit(store, now),
		app.NewHasPremium(store, now),
		logger,
	)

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

func storeVerifier(cfg Config) (app.StoreVerifier, error) {
	switch cfg.StoreAdapter {
	case "fake":
		return storefake.New(), nil
	case "live":
		return storerouter.New(
			appstore.New(appstore.Config{BearerToken: cfg.AppStoreToken, Sandbox: cfg.AppStoreSandbox}),
			googleplay.New(googleplay.Config{PackageName: cfg.GooglePlayPackage, AccessToken: cfg.GooglePlayToken}),
		), nil
	default:
		return nil, fmt.Errorf("unsupported STORE_ADAPTER %q", cfg.StoreAdapter)
	}
}
