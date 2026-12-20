package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/contentgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/httpapi"
)

type stubStories struct{ err error }

func (s stubStories) ListStories(context.Context) ([]contentgrpc.Story, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []contentgrpc.Story{
		{ID: "utilities", Title: "u", Body: "u"},
		{ID: "electricity_modes", Title: "e", Body: "e"},
		{ID: "insurance", Title: "i", Body: "i"},
		{ID: "registration", Title: "r", Body: "r"},
	}, nil
}

func (s stubStories) GetStory(_ context.Context, id string) (contentgrpc.Story, error) {
	if s.err != nil {
		return contentgrpc.Story{}, s.err
	}
	if id != "insurance" {
		return contentgrpc.Story{}, contentgrpc.ErrStoryNotFound
	}
	return contentgrpc.Story{ID: id, Title: "t", Body: "b"}, nil
}

func newHandler(stories httpapi.Stories) http.Handler {
	return httpapi.NewHandler(httpapi.NewServer(stories), slog.New(slog.DiscardHandler))
}

func do(t *testing.T, h http.Handler, path string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	return rec, body
}

func TestListStories(t *testing.T) {
	t.Parallel()
	rec, body := do(t, newHandler(stubStories{}), "/v1/stories")

	require.Equal(t, http.StatusOK, rec.Code)
	stories, ok := body["stories"].([]any)
	require.True(t, ok)
	require.Len(t, stories, 4)
	assert.Equal(t, map[string]any{"id": "utilities", "title": "u", "body": "u"}, stories[0])
}

func TestGetStory(t *testing.T) {
	t.Parallel()
	h := newHandler(stubStories{})
	tests := []struct {
		path     string
		wantCode int
		wantBody map[string]any
	}{
		{"/v1/stories/insurance", http.StatusOK, map[string]any{"id": "insurance", "title": "t", "body": "b"}},
		{"/v1/stories/taxes", http.StatusNotFound, map[string]any{
			"error": map[string]any{"code": "story_not_found", "message": "no such story"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()
			rec, body := do(t, h, tt.path)
			assert.Equal(t, tt.wantCode, rec.Code)
			assert.Equal(t, tt.wantBody, body)
		})
	}
}

func TestUnimplementedOperationIs501(t *testing.T) {
	t.Parallel()
	rec, body := do(t, newHandler(stubStories{}), "/v1/apartments")

	require.Equal(t, http.StatusNotImplemented, rec.Code)
	assert.Equal(t, map[string]any{
		"error": map[string]any{"code": "not_implemented", "message": "not implemented"},
	}, body)
}

func TestUnknownPathIsJSONNotFound(t *testing.T) {
	t.Parallel()
	rec, body := do(t, newHandler(stubStories{}), "/v1/stories/")

	require.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.Equal(t, map[string]any{
		"error": map[string]any{"code": "not_found", "message": "not found"},
	}, body)
}

func TestMethodNotAllowedIsJSON(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	newHandler(stubStories{}).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/stories", http.NoBody))

	require.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.Contains(t, rec.Header().Get("Allow"), http.MethodGet)
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	assert.Equal(t, map[string]any{
		"error": map[string]any{"code": "method_not_allowed", "message": "method not allowed"},
	}, body)
}

func TestInvalidApartmentIDIsBadRequest(t *testing.T) {
	t.Parallel()
	rec, body := do(t, newHandler(stubStories{}), "/v1/apartments/not-a-uuid")

	require.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "bad_request", body["error"].(map[string]any)["code"])
}

func TestMissingIdempotencyKeyIsBadRequest(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/apartments", http.NoBody)
	newHandler(stubStories{}).ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	assert.Equal(t, "bad_request", body["error"].(map[string]any)["code"])
}

func TestInternalErrorDoesNotLeak(t *testing.T) {
	t.Parallel()
	h := newHandler(stubStories{err: errors.New("dial tcp 10.0.0.5:9090")})

	for _, path := range []string{"/v1/stories", "/v1/stories/insurance"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			rec, body := do(t, h, path)
			assert.Equal(t, http.StatusInternalServerError, rec.Code)
			assert.NotContains(t, rec.Body.String(), "10.0.0.5")
			assert.Equal(t, "internal", body["error"].(map[string]any)["code"])
		})
	}
}
