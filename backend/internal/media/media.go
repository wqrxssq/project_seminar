// Package media is the composition root of the media service. Run is the
// only exported entry point; everything else stays in internal/.
package media

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/adapters/documentsgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/adapters/ids"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/adapters/membershipgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/adapters/s3"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/riverx"
)

const Name = "media"

type Config struct {
	ListenAddr         string `env:"LISTEN_ADDR"      envDefault:":8080"`
	GRPCListenAddr     string `env:"GRPC_LISTEN_ADDR" envDefault:":9090"`
	DatabaseURL        string `env:"DATABASE_URL,required"`
	MembershipGRPCAddr string `env:"MEMBERSHIP_GRPC_ADDR,required"`
	DocumentsGRPCAddr  string `env:"DOCUMENTS_GRPC_ADDR,required"`
	NATSURL            string `env:"NATS_URL,required"`
	NATSStreamReplicas int    `env:"NATS_STREAM_REPLICAS" envDefault:"1"`
	S3Endpoint         string `env:"S3_ENDPOINT,required"`
	S3PublicEndpoint   string `env:"S3_PUBLIC_ENDPOINT"`
	S3Region           string `env:"S3_REGION" envDefault:"us-east-1"`
	S3Bucket           string `env:"S3_BUCKET" envDefault:"media"`
	S3AccessKey        string `env:"S3_ACCESS_KEY,required"`
	S3SecretKey        string `env:"S3_SECRET_KEY,required"`
	S3UsePathStyle     bool   `env:"S3_USE_PATH_STYLE" envDefault:"true"`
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

	documentsConn, err := grpcx.Dial(cfg.DocumentsGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = documentsConn.Close() }()

	blobs, err := s3.New(ctx, s3.Config{
		Endpoint:       cfg.S3Endpoint,
		PublicEndpoint: cfg.S3PublicEndpoint,
		Region:         cfg.S3Region,
		Bucket:         cfg.S3Bucket,
		AccessKey:      cfg.S3AccessKey,
		SecretKey:      cfg.S3SecretKey,
		UsePathStyle:   cfg.S3UsePathStyle,
	})
	if err != nil {
		return err
	}
	if err := blobs.EnsureBucket(ctx); err != nil {
		return err
	}

	store := postgres.NewRepository(pool)
	members := membershipgrpc.New(membershipConn)
	docs := documentsgrpc.New(documentsConn)
	tx := pg.NewTxManager(pool)
	outboxStore := outbox.NewStore(pool)
	events := postgres.NewEvents(outboxStore)
	grpcAPI := grpcserver.NewServer(
		app.NewReserveObject(store, blobs, ids.New()),
		app.NewCompleteObject(store, members, blobs, tx, events),
		app.NewDownloadObject(store, members, docs, blobs),
		logger,
	)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go runEvents(runCtx, logger, cfg, pool, outboxStore)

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

func runEvents(ctx context.Context, logger *slog.Logger, cfg Config, pool *pgxpool.Pool, store *outbox.Store) {
	for {
		err := startEvents(ctx, logger, cfg, pool, store)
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

func startEvents(ctx context.Context, logger *slog.Logger, cfg Config, pool *pgxpool.Pool, store *outbox.Store) error {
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

	logger.InfoContext(ctx, "event pipeline started")
	<-ctx.Done()
	return nil
}
