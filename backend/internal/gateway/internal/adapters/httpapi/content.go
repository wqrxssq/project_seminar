package httpapi

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/contentgrpc"
)

func (s *Server) ListStories(ctx context.Context, _ ListStoriesRequestObject) (ListStoriesResponseObject, error) {
	stories, err := s.stories.ListStories(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Story, 0, len(stories))
	for _, st := range stories {
		out = append(out, toDTO(st))
	}
	return ListStories200JSONResponse{Stories: out}, nil
}

func (s *Server) GetStory(ctx context.Context, req GetStoryRequestObject) (GetStoryResponseObject, error) {
	story, err := s.stories.GetStory(ctx, string(req.StoryId))
	if errors.Is(err, contentgrpc.ErrStoryNotFound) {
		return GetStory404JSONResponse{NotFoundJSONResponse: notFound("story_not_found", "no such story")}, nil
	}
	if err != nil {
		return nil, err
	}
	return GetStory200JSONResponse(toDTO(story)), nil
}

func toDTO(s contentgrpc.Story) Story {
	return Story{Id: StoryId(s.ID), Title: s.Title, Body: s.Body}
}
