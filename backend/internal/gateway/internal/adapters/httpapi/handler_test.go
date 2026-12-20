package httpapi_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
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
	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/idempotency"
)

const testUserID = "11111111-1111-4111-8111-111111111111"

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

type testAPI struct {
	handler http.Handler
	token   string
}

func newAPI(t *testing.T, stories httpapi.Stories) testAPI {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	token, _, err := accesstoken.NewSigner(priv).Issue(testUserID)
	require.NoError(t, err)
	return testAPI{
		handler: httpapi.NewHandler(httpapi.NewServer(stories), accesstoken.NewParser(pub), idempotency.NewMemory(), slog.New(slog.DiscardHandler)),
		token:   token,
	}
}

func do(t *testing.T, api testAPI, method, path string, body []byte, auth bool) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	return doKey(t, api, method, path, body, auth, "")
}

func doKey(t *testing.T, api testAPI, method, path string, body []byte, auth bool, key string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		req.Header.Set("Authorization", "Bearer "+api.token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	api.handler.ServeHTTP(rec, req)
	var parsed map[string]any
	if rec.Body.Len() > 0 {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &parsed), rec.Body.String())
	}
	return rec, parsed
}

func TestListStories(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodGet, "/v1/stories", nil, true)

	require.Equal(t, http.StatusOK, rec.Code)
	stories, ok := body["stories"].([]any)
	require.True(t, ok)
	require.Len(t, stories, 4)
	assert.Equal(t, map[string]any{"id": "utilities", "title": "u", "body": "u"}, stories[0])
}

func TestGetStory(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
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
			rec, body := do(t, api, http.MethodGet, tt.path, nil, true)
			assert.Equal(t, tt.wantCode, rec.Code)
			assert.Equal(t, tt.wantBody, body)
		})
	}
}

func TestMissingTokenIsUnauthorized(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodGet, "/v1/stories", nil, false)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, map[string]any{
		"error": map[string]any{"code": "unauthorized", "message": "missing or invalid access token"},
	}, body)
}

func TestInvalidTokenIsUnauthorized(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/stories", http.NoBody)
	req.Header.Set("Authorization", "Bearer not-a-jwt")
	rec := httptest.NewRecorder()
	api.handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	assert.Equal(t, "unauthorized", body["error"].(map[string]any)["code"])
}

func TestProtectedUnimplementedWithoutTokenIsUnauthorized(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodGet, "/v1/apartments", nil, false)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, "unauthorized", body["error"].(map[string]any)["code"])
}

func TestUnimplementedOperationIs501(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodGet, "/v1/apartments", nil, true)

	require.Equal(t, http.StatusNotImplemented, rec.Code)
	assert.Equal(t, map[string]any{
		"error": map[string]any{"code": "not_implemented", "message": "not implemented"},
	}, body)
}

func TestPublicAuthRouteStaysUnimplementedWithoutToken(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodPost, "/v1/auth/codes", []byte(`{"phone":"+79991234567"}`), false)

	require.Equal(t, http.StatusNotImplemented, rec.Code)
	assert.Equal(t, "not_implemented", body["error"].(map[string]any)["code"])
}

func TestUnknownPathIsJSONNotFound(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodGet, "/v1/stories/", nil, true)

	require.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.Equal(t, map[string]any{
		"error": map[string]any{"code": "not_found", "message": "not found"},
	}, body)
}

func TestMethodNotAllowedIsJSON(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodPost, "/v1/stories", []byte(`{"id":"taxes"}`), true)

	require.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.Contains(t, rec.Header().Get("Allow"), http.MethodGet)
	assert.Equal(t, map[string]any{
		"error": map[string]any{"code": "method_not_allowed", "message": "method not allowed"},
	}, body)
}

func TestInvalidApartmentIDIsBadRequest(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodGet, "/v1/apartments/not-a-uuid", nil, true)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "bad_request", body["error"].(map[string]any)["code"])
}

func TestMissingIdempotencyKeyIsBadRequest(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodPost, "/v1/apartments", nil, true)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "bad_request", body["error"].(map[string]any)["code"])
}

func TestIdempotencyReplayAndConflict(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	first, firstBody := doKey(t, api, http.MethodPost, "/v1/apartments", []byte(`{"role":"resident"}`), true, "apt-1")
	require.Equal(t, http.StatusNotImplemented, first.Code)
	assert.Equal(t, "not_implemented", firstBody["error"].(map[string]any)["code"])

	replay, replayBody := doKey(t, api, http.MethodPost, "/v1/apartments", []byte(`{"role":"resident"}`), true, "apt-1")
	require.Equal(t, http.StatusNotImplemented, replay.Code)
	assert.Equal(t, firstBody, replayBody)

	conflict, conflictBody := doKey(t, api, http.MethodPost, "/v1/apartments", []byte(`{"role":"landlord"}`), true, "apt-1")
	require.Equal(t, http.StatusUnprocessableEntity, conflict.Code)
	assert.Equal(t, "idempotency_key_reused", conflictBody["error"].(map[string]any)["code"])
}

func TestInternalErrorDoesNotLeak(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{err: errors.New("dial tcp 10.0.0.5:9090")})

	for _, path := range []string{"/v1/stories", "/v1/stories/insurance"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			rec, body := do(t, api, http.MethodGet, path, nil, true)
			assert.Equal(t, http.StatusInternalServerError, rec.Code)
			assert.NotContains(t, rec.Body.String(), "10.0.0.5")
			assert.Equal(t, "internal", body["error"].(map[string]any)["code"])
		})
	}
}
