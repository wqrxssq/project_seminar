// Package gateway is the composition root of api-gateway. Run is the only
// exported entry point; everything else stays in internal/.
package gateway

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/caarlos0/env/v11"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/billinggrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/calendargrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/contentgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/documentsgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/historygrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/httpapi"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/identitygrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/mediagrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/membershipgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/meteringgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/notificationgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/passportgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/paymentsgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/idempotency"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
)

const Name = "api-gateway"

type Config struct {
	ListenAddr           string `env:"LISTEN_ADDR"        envDefault:":8080"`
	ContentGRPCAddr      string `env:"CONTENT_GRPC_ADDR,required"`
	IdentityGRPCAddr     string `env:"IDENTITY_GRPC_ADDR,required"`
	PassportGRPCAddr     string `env:"PASSPORT_GRPC_ADDR,required"`
	MembershipGRPCAddr   string `env:"MEMBERSHIP_GRPC_ADDR,required"`
	BillingGRPCAddr      string `env:"BILLING_GRPC_ADDR,required"`
	MeteringGRPCAddr     string `env:"METERING_GRPC_ADDR,required"`
	MediaGRPCAddr        string `env:"MEDIA_GRPC_ADDR,required"`
	CalendarGRPCAddr     string `env:"CALENDAR_GRPC_ADDR,required"`
	NotificationGRPCAddr string `env:"NOTIFICATION_GRPC_ADDR,required"`
	PaymentsGRPCAddr     string `env:"PAYMENTS_GRPC_ADDR,required"`
	DocumentsGRPCAddr    string `env:"DOCUMENTS_GRPC_ADDR,required"`
	HistoryGRPCAddr      string `env:"HISTORY_GRPC_ADDR,required"`
	JWTPublicKey         string `env:"JWT_PUBLIC_KEY,required"`
	NATSURL              string `env:"NATS_URL,required"`
	NATSStreamReplicas   int    `env:"NATS_STREAM_REPLICAS" envDefault:"1"`
	InviteLinkBase       string `env:"INVITE_LINK_BASE" envDefault:"kvartirnik://invites"`
}

func Run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	if err := profile.Check(); err != nil {
		return fmt.Errorf("config: %w", err)
	}

	contentConn, err := grpcx.Dial(cfg.ContentGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = contentConn.Close() }()

	identityConn, err := grpcx.Dial(cfg.IdentityGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = identityConn.Close() }()

	passportConn, err := grpcx.Dial(cfg.PassportGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = passportConn.Close() }()

	membershipConn, err := grpcx.Dial(cfg.MembershipGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = membershipConn.Close() }()

	billingConn, err := grpcx.Dial(cfg.BillingGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = billingConn.Close() }()

	meteringConn, err := grpcx.Dial(cfg.MeteringGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = meteringConn.Close() }()

	mediaConn, err := grpcx.Dial(cfg.MediaGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = mediaConn.Close() }()

	calendarConn, err := grpcx.Dial(cfg.CalendarGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = calendarConn.Close() }()

	notificationConn, err := grpcx.Dial(cfg.NotificationGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = notificationConn.Close() }()

	paymentsConn, err := grpcx.Dial(cfg.PaymentsGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = paymentsConn.Close() }()

	documentsConn, err := grpcx.Dial(cfg.DocumentsGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = documentsConn.Close() }()

	historyConn, err := grpcx.Dial(cfg.HistoryGRPCAddr)
	if err != nil {
		return err
	}
	defer func() { _ = historyConn.Close() }()

	pub, err := accesstoken.ParsePublicKey([]byte(cfg.JWTPublicKey))
	if err != nil {
		return err
	}

	natsConn, err := natsx.Connect(ctx, cfg.NATSURL, Name)
	if err != nil {
		return err
	}
	defer natsConn.Close()

	store, err := idempotency.OpenNATS(ctx, natsConn, cfg.NATSStreamReplicas)
	if err != nil {
		return err
	}

	api := httpapi.NewServer(
		contentgrpc.New(contentConn),
		identitygrpc.New(identityConn),
		passportgrpc.New(passportConn),
		membershipgrpc.New(membershipConn),
		billinggrpc.New(billingConn),
		meteringgrpc.New(meteringConn),
		mediagrpc.New(mediaConn),
		calendargrpc.New(calendarConn),
		notificationgrpc.New(notificationConn),
		paymentsgrpc.New(paymentsConn),
		documentsgrpc.New(documentsConn),
		historygrpc.New(historyConn),
	)
	api.UseInviteLinkBase(cfg.InviteLinkBase)
	return httpserver.Run(ctx, logger, httpserver.Config{
		Service: Name,
		Addr:    cfg.ListenAddr,
		Routes:  httpapi.NewHandler(api, accesstoken.NewParser(pub), store, logger),
		Wrap:    httpapi.Wrap,
	})
}
