package grpcserver_test

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
	contentv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/content/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

type stubRepo struct{ err error }

func (s stubRepo) ListStories(context.Context) ([]domain.Story, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []domain.Story{
		{ID: domain.Utilities, Title: "u", Body: "u"},
		{ID: domain.ElectricityModes, Title: "e", Body: "e"},
		{ID: domain.Insurance, Title: "i", Body: "i"},
		{ID: domain.Registration, Title: "r", Body: "r"},
	}, nil
}

func (s stubRepo) GetStory(_ context.Context, id domain.StoryID) (domain.Story, error) {
	if s.err != nil {
		return domain.Story{}, s.err
	}
	return domain.Story{ID: id, Title: "t", Body: "b"}, nil
}

func TestListStories(t *testing.T) {
	t.Parallel()
	client := start(t, stubRepo{})

	resp, err := client.ListStories(rpcCtx(t), &contentv1.ListStoriesRequest{})
	require.NoError(t, err)
	require.Len(t, resp.GetStories(), 4)
	assert.Equal(t, "utilities", resp.GetStories()[0].GetId())
}

func TestGetStory(t *testing.T) {
	t.Parallel()
	client := start(t, stubRepo{})

	got, err := client.GetStory(rpcCtx(t), &contentv1.GetStoryRequest{StoryId: "insurance"})
	require.NoError(t, err)
	assert.Equal(t, &contentv1.Story{Id: "insurance", Title: "t", Body: "b"}, got.GetStory())

	_, err = client.GetStory(rpcCtx(t), &contentv1.GetStoryRequest{StoryId: "taxes"})
	require.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func TestInternalErrorDoesNotLeak(t *testing.T) {
	t.Parallel()
	client := start(t, stubRepo{err: errors.New("dial tcp 10.0.0.5:5432")})

	_, err := client.ListStories(rpcCtx(t), &contentv1.ListStoriesRequest{})
	require.Error(t, err)
	assert.Equal(t, codes.Internal, status.Code(err))
	assert.NotContains(t, err.Error(), "10.0.0.5")

	_, err = client.GetStory(rpcCtx(t), &contentv1.GetStoryRequest{StoryId: "insurance"})
	require.Error(t, err)
	assert.Equal(t, codes.Internal, status.Code(err))
	assert.NotContains(t, err.Error(), "10.0.0.5")
}

func start(t *testing.T, repo app.StoryRepository) contentv1.ContentServiceClient {
	t.Helper()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	srv := grpcserver.NewServer(app.NewListStories(repo), app.NewGetStory(repo), slog.New(slog.DiscardHandler))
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
	require.Eventually(t, func() bool {
		_, err := contentv1.NewContentServiceClient(conn).ListStories(rpcCtx(t), &contentv1.ListStoriesRequest{})
		return err == nil || status.Code(err) == codes.Internal
	}, 5*time.Second, 20*time.Millisecond)
	return contentv1.NewContentServiceClient(conn)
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
