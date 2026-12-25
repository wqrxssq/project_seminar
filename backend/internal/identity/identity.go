// Package identity is the composition root of the identity service. Run is
// the only exported entry point; everything else stays in internal/.
package identity

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/caarlos0/env/v11"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/clock"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/secrets"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/sms"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/tokensigner"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
)

const Name = "identity"

type Config struct {
	ListenAddr     string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	JWTPrivateKey  string `env:"JWT_PRIVATE_KEY,required"`
	DatabaseURL    string `env:"DATABASE_URL,required"`
	OTPPepper      string `env:"OTP_PEPPER,required"`
	SMSAdapter     string `env:"SMS_ADAPTER" envDefault:"log"`
	SMSRUAPIID     string `env:"SMSRU_API_ID"`
	SMSRUFrom      string `env:"SMSRU_FROM"`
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
	sender, err := smsSender(cfg, logger)
	if err != nil {
		return err
	}

	priv, err := accesstoken.ParsePrivateKey([]byte(cfg.JWTPrivateKey))
	if err != nil {
		return err
	}

	pool, err := pg.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	store := postgres.NewRepository(pool)
	tx := pg.NewTxManager(pool)
	hasher := secrets.NewHasher(cfg.OTPPepper)
	gen := secrets.NewGenerator()
	signer := tokensigner.New(accesstoken.NewSigner(priv))
	now := clock.System{}

	grpcAPI := grpcserver.NewServer(
		app.NewIssueAccessToken(signer),
		app.NewRequestSignInCode(store, sender, hasher, gen, now),
		app.NewCreateSession(store, tx, hasher, gen, signer, now),
		app.NewRefreshSession(store, tx, gen, signer, now),
		app.NewRevokeSession(store, now),
		app.NewPutDevice(store, now),
		app.NewListUserDevices(store),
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

func smsSender(cfg Config, logger *slog.Logger) (app.SMSSender, error) {
	switch cfg.SMSAdapter {
	case "log":
		return sms.NewLogSender(logger), nil
	case "live":
		sender, err := sms.NewLiveSender(sms.LiveConfig{APIID: cfg.SMSRUAPIID, From: cfg.SMSRUFrom})
		if err != nil {
			return nil, err
		}
		return sender, nil
	default:
		return nil, fmt.Errorf("unsupported SMS_ADAPTER %q", cfg.SMSAdapter)
	}
}
