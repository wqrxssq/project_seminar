package reqid_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/reqid"
)

func TestValid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		id   string
		want bool
	}{
		{"client-1", true},
		{"A._-09", true},
		{"", false},
		{"has space", false},
		{"inject\nid", false},
		{string(make([]byte, 129)), false},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, reqid.Valid(tt.id))
		})
	}
}

func TestChooseKeepsValidIncoming(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "client-1", reqid.Choose("client-1"))
}

func TestChooseReplacesInvalidIncoming(t *testing.T) {
	t.Parallel()
	got := reqid.Choose("bad id")
	assert.True(t, reqid.Valid(got))
	assert.NotEqual(t, "bad id", got)
}

func TestMiddlewareEchoesAndStoresID(t *testing.T) {
	t.Parallel()
	var seen string
	h := reqid.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = reqid.FromContext(r.Context())
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ping", http.NoBody)
	req.Header.Set(reqid.Header, "client-1")
	h.ServeHTTP(rec, req)

	assert.Equal(t, "client-1", rec.Header().Get(reqid.Header))
	assert.Equal(t, "client-1", seen)
}

func TestMiddlewareGeneratesWhenMissing(t *testing.T) {
	t.Parallel()
	h := reqid.Middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ping", http.NoBody))

	got := rec.Header().Get(reqid.Header)
	require.NotEmpty(t, got)
	assert.True(t, reqid.Valid(got))
}
