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

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/httpapi"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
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

func newHandler(repo app.StoryRepository) http.Handler {
	srv := httpapi.NewServer(app.NewListStories(repo), app.NewGetStory(repo))
	return httpapi.NewHandler(srv, slog.New(slog.DiscardHandler))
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
	rec, body := do(t, newHandler(stubRepo{}), "/v1/stories")

	require.Equal(t, http.StatusOK, rec.Code)
	stories, ok := body["stories"].([]any)
	require.True(t, ok)
	require.Len(t, stories, 4)
	assert.Equal(t, map[string]any{"id": "utilities", "title": "u", "body": "u"}, stories[0])
}

func TestGetStory(t *testing.T) {
	t.Parallel()
	h := newHandler(stubRepo{})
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

func TestInternalErrorDoesNotLeak(t *testing.T) {
	t.Parallel()
	rec, body := do(t, newHandler(stubRepo{err: errors.New("dial tcp 10.0.0.5:5432")}), "/v1/stories")

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), "10.0.0.5")
	assert.Equal(t, "internal", body["error"].(map[string]any)["code"])
}
