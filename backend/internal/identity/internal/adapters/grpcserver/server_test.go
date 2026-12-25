package grpcserver_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/identity/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/tokensigner"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

const userID = "11111111-1111-4111-8111-111111111111"

func TestIssueAccessToken(t *testing.T) {
	t.Parallel()
	client, parser := start(t)

	resp, err := client.IssueAccessToken(rpcCtx(t), &identityv1.IssueAccessTokenRequest{UserId: userID})
	require.NoError(t, err)
	assert.Equal(t, int32(900), resp.GetExpiresIn())

	got, err := parser.Parse(resp.GetAccessToken())
	require.NoError(t, err)
	assert.Equal(t, userID, got)
}

func TestIssueAccessTokenRejectsBadUserID(t *testing.T) {
	t.Parallel()
	client, _ := start(t)

	_, err := client.IssueAccessToken(rpcCtx(t), &identityv1.IssueAccessTokenRequest{UserId: "nope"})
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func start(t *testing.T) (identityv1.IdentityServiceClient, *accesstoken.Parser) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	issue := app.NewIssueAccessToken(tokensigner.New(accesstoken.NewSigner(priv)))
	srv := grpcserver.NewServer(issue, nil, nil, nil, nil, nil, nil, slog.New(slog.DiscardHandler))
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr:     addr,
			Register: grpcserver.Bind(srv),
		})
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	client := identityv1.NewIdentityServiceClient(conn)
	require.Eventually(t, func() bool {
		_, err := client.IssueAccessToken(rpcCtx(t), &identityv1.IssueAccessTokenRequest{UserId: userID})
		return err == nil
	}, 5*time.Second, 20*time.Millisecond)
	return client, accesstoken.NewParser(pub)
}

func rpcCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	t.Cleanup(cancel)
	return ctx
}

func freeAddr(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())
	return addr
}
