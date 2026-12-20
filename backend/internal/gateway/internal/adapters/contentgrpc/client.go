// Package contentgrpc calls content.v1.ContentService.
package contentgrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	contentv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/content/v1"
)

const rpcTimeout = 2 * time.Second

// ErrStoryNotFound is returned when content reports that the id is unknown.
var ErrStoryNotFound = errors.New("story not found")

// Story is one card as returned by content.
type Story struct {
	ID    string
	Title string
	Body  string
}

// Client is a ContentService client with a per-RPC deadline.
type Client struct {
	api contentv1.ContentServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: contentv1.NewContentServiceClient(conn)}
}

func (c *Client) ListStories(ctx context.Context) ([]Story, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListStories(ctx, &contentv1.ListStoriesRequest{})
	if err != nil {
		return nil, fmt.Errorf("list stories: %w", err)
	}
	out := make([]Story, 0, len(resp.GetStories()))
	for _, s := range resp.GetStories() {
		out = append(out, fromProto(s))
	}
	return out, nil
}

func (c *Client) GetStory(ctx context.Context, id string) (Story, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.GetStory(ctx, &contentv1.GetStoryRequest{StoryId: id})
	if status.Code(err) == codes.NotFound {
		return Story{}, ErrStoryNotFound
	}
	if err != nil {
		return Story{}, fmt.Errorf("get story %q: %w", id, err)
	}
	return fromProto(resp.GetStory()), nil
}

func fromProto(s *contentv1.Story) Story {
	if s == nil {
		return Story{}
	}
	return Story{ID: s.GetId(), Title: s.GetTitle(), Body: s.GetBody()}
}
