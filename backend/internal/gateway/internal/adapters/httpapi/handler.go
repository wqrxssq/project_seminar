package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/contentgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/idempotency"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/reqid"
)

// Stories is the content backend the HTTP adapter needs.
type Stories interface {
	ListStories(ctx context.Context) ([]contentgrpc.Story, error)
	GetStory(ctx context.Context, id string) (contentgrpc.Story, error)
}

var _ StrictServerInterface = (*Server)(nil)

// Server routes each OpenAPI tag. Only content is live; every other
// operation returns errNotImplemented until its domain is wired.
type Server struct {
	stories Stories
}

func NewServer(stories Stories) *Server {
	return &Server{stories: stories}
}

// NewHandler wraps the strict server. Internal errors are logged here and
// never leak their text to the client. parser checks the access JWT on every
// route except the public auth posts. store replays Idempotency-Key retries.
func NewHandler(s *Server, parser TokenParser, store idempotency.Store, logger *slog.Logger) http.Handler {
	strict := StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, errNotImplemented) {
				writeError(w, http.StatusNotImplemented, "not_implemented", "not implemented")
				return
			}
			logger.ErrorContext(r.Context(), "request failed",
				"path", r.URL.Path,
				"request_id", reqid.FromContext(r.Context()),
				"err", err,
			)
			writeError(w, http.StatusInternalServerError, "internal", "internal error")
		},
	}
	api := HandlerWithOptions(NewStrictHandlerWithOptions(s, nil, strict), StdHTTPServerOptions{
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		},
	})
	return JSONErrors(RequireAccessToken(parser, idempotency.Middleware(store, UserIDFromContext, api)))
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
