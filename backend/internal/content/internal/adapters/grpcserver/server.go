// Package grpcserver serves content.v1 on top of the story use cases.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
	contentv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/content/v1"
)

// Server implements contentv1.ContentServiceServer.
type Server struct {
	contentv1.UnimplementedContentServiceServer
	list   *app.ListStories
	get    *app.GetStory
	logger *slog.Logger
}

func NewServer(list *app.ListStories, get *app.GetStory, logger *slog.Logger) *Server {
	return &Server{list: list, get: get, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		contentv1.RegisterContentServiceServer(srv, s)
	}
}

func (s *Server) ListStories(ctx context.Context, _ *contentv1.ListStoriesRequest) (*contentv1.ListStoriesResponse, error) {
	stories, err := s.list.Handle(ctx)
	if err != nil {
		return nil, s.internal(ctx, "ListStories", err)
	}
	out := make([]*contentv1.Story, 0, len(stories))
	for _, st := range stories {
		out = append(out, toProto(st))
	}
	return &contentv1.ListStoriesResponse{Stories: out}, nil
}

func (s *Server) GetStory(ctx context.Context, req *contentv1.GetStoryRequest) (*contentv1.GetStoryResponse, error) {
	story, err := s.get.Handle(ctx, req.GetStoryId())
	if errors.Is(err, domain.ErrStoryNotFound) {
		return nil, status.Error(codes.NotFound, "story not found") //nolint:wrapcheck // gRPC status must stay a status error
	}
	if err != nil {
		return nil, s.internal(ctx, "GetStory", err)
	}
	return &contentv1.GetStoryResponse{Story: toProto(story)}, nil
}

func (s *Server) internal(ctx context.Context, method string, err error) error {
	s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
	return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
}

func toProto(s domain.Story) *contentv1.Story {
	return &contentv1.Story{Id: string(s.ID), Title: s.Title, Body: s.Body}
}
