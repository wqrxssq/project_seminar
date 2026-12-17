package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
)

var _ StrictServerInterface = (*Server)(nil)

type Server struct {
	list *app.ListStories
	get  *app.GetStory
}

func NewServer(list *app.ListStories, get *app.GetStory) *Server {
	return &Server{list: list, get: get}
}

// NewHandler wraps the strict server. Internal errors are logged here and
// never leak their text to the client.
func NewHandler(s *Server, logger *slog.Logger) http.Handler {
	opts := StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.ErrorContext(r.Context(), "request failed", "path", r.URL.Path, "err", err)
			writeError(w, http.StatusInternalServerError, "internal", "internal error")
		},
	}
	return Handler(NewStrictHandlerWithOptions(s, nil, opts))
}

func (s *Server) ListStories(ctx context.Context, _ ListStoriesRequestObject) (ListStoriesResponseObject, error) {
	stories, err := s.list.Handle(ctx)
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
	story, err := s.get.Handle(ctx, string(req.StoryId))
	if errors.Is(err, domain.ErrStoryNotFound) {
		return GetStory404JSONResponse{NotFoundJSONResponse: notFound("story_not_found", "no such story")}, nil
	}
	if err != nil {
		return nil, err
	}
	return GetStory200JSONResponse(toDTO(story)), nil
}

func toDTO(s domain.Story) Story {
	return Story{Id: StoryId(s.ID), Title: s.Title, Body: s.Body}
}

func notFound(code, msg string) NotFoundJSONResponse {
	var e NotFoundJSONResponse
	e.Error.Code = code
	e.Error.Message = msg
	return e
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	var e Error
	e.Error.Code = code
	e.Error.Message = msg
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(e)
}
