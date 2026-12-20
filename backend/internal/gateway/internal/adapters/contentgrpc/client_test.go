package contentgrpc_test

import (
	"context"
	"log/slog"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/contentgrpc"
	contentv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/content/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

type stubContent struct {
	contentv1.UnimplementedContentServiceServer
}

func (stubContent) ListStories(context.Context, *contentv1.ListStoriesRequest) (*contentv1.ListStoriesResponse, error) {
	return &contentv1.ListStoriesResponse{Stories: []*contentv1.Story{
		{Id: "utilities", Title: "u", Body: "u"},
	}}, nil
}

func (stubContent) GetStory(_ context.Context, req *contentv1.GetStoryRequest) (*contentv1.GetStoryResponse, error) {
	if req.GetStoryId() != "insurance" {
		return nil, status.Error(codes.NotFound, "story not found")
	}
	return &contentv1.GetStoryResponse{Story: &contentv1.Story{Id: "insurance", Title: "t", Body: "b"}}, nil
}

type failContent struct {
	contentv1.UnimplementedContentServiceServer
}

func (failContent) ListStories(context.Context, *contentv1.ListStoriesRequest) (*contentv1.ListStoriesResponse, error) {
	return nil, status.Error(codes.Internal, "dial tcp 10.0.0.5:5432")
}

func (failContent) GetStory(context.Context, *contentv1.GetStoryRequest) (*contentv1.GetStoryResponse, error) {
	return nil, status.Error(codes.Internal, "dial tcp 10.0.0.5:5432")
}

type slowContent struct {
	contentv1.UnimplementedContentServiceServer
}

func (slowContent) ListStories(ctx context.Context, _ *contentv1.ListStoriesRequest) (*contentv1.ListStoriesResponse, error) {
	<-ctx.Done()
	return nil, ctx.Err() //nolint:wrapcheck // test stub returns the RPC context error as-is
}

func TestClientMapsStoriesAndNotFound(t *testing.T) {
	t.Parallel()
	client := start(t, stubContent{})

	stories, err := client.ListStories(t.Context())
	require.NoError(t, err)
	require.Equal(t, []contentgrpc.Story{{ID: "utilities", Title: "u", Body: "u"}}, stories)

	got, err := client.GetStory(t.Context(), "insurance")
	require.NoError(t, err)
	assert.Equal(t, contentgrpc.Story{ID: "insurance", Title: "t", Body: "b"}, got)

	_, err = client.GetStory(t.Context(), "taxes")
	assert.ErrorIs(t, err, contentgrpc.ErrStoryNotFound)
}

func TestClientPropagatesInternal(t *testing.T) {
	t.Parallel()
	client := start(t, failContent{})

	_, err := client.ListStories(t.Context())
	require.Error(t, err)
	assert.Equal(t, codes.Internal, status.Code(err))

	_, err = client.GetStory(t.Context(), "insurance")
	require.Error(t, err)
	assert.Equal(t, codes.Internal, status.Code(err))
}

func TestClientDeadlineExceeded(t *testing.T) {
	t.Parallel()
	client := start(t, slowContent{})

	_, err := client.ListStories(t.Context())
	require.Error(t, err)
	assert.Equal(t, codes.DeadlineExceeded, status.Code(err))
}

func start(t *testing.T, srv contentv1.ContentServiceServer) *contentgrpc.Client {
	t.Helper()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(s *grpc.Server) {
				contentv1.RegisterContentServiceServer(s, srv)
			},
		})
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	require.NoError(t, grpcx.WaitReady(t.Context(), addr))

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return contentgrpc.New(conn)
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
