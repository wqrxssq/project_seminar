package sms_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/sms"
)

func TestNewLiveSenderRejectsEmptyAPIID(t *testing.T) {
	t.Parallel()
	_, err := sms.NewLiveSender(sms.LiveConfig{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "SMSRU_API_ID")
}

func TestLiveSenderPostsOTP(t *testing.T) {
	t.Parallel()
	var gotMethod, gotPath, gotType string
	var gotForm map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotType = r.Header.Get("Content-Type")
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		gotForm = map[string]string{
			"api_id": r.Form.Get("api_id"),
			"to":     r.Form.Get("to"),
			"msg":    r.Form.Get("msg"),
			"json":   r.Form.Get("json"),
			"ttl":    r.Form.Get("ttl"),
			"from":   r.Form.Get("from"),
		}
		writeSMSRU(t, w, smsruReply{status: "OK", code: 100, phone: "79991234567", itemStatus: "OK", itemCode: 100})
	}))
	t.Cleanup(srv.Close)

	sender, err := sms.NewLiveSender(sms.LiveConfig{
		APIID: "test-api-id", From: "Kvartirnik", BaseURL: srv.URL,
	})
	require.NoError(t, err)
	require.NoError(t, sender.Send(t.Context(), "+79991234567", "123456"))

	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "/sms/send", gotPath)
	assert.Equal(t, "application/x-www-form-urlencoded", gotType)
	assert.Equal(t, "test-api-id", gotForm["api_id"])
	assert.Equal(t, "79991234567", gotForm["to"])
	assert.Equal(t, "Код входа: 123456", gotForm["msg"])
	assert.Equal(t, "1", gotForm["json"])
	assert.Equal(t, "5", gotForm["ttl"])
	assert.Equal(t, "Kvartirnik", gotForm["from"])
}

func TestLiveSenderProviderErrorOmitsPhoneAndCode(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeSMSRU(t, w, smsruReply{status: "OK", code: 100, phone: "79991234567", itemStatus: "ERROR", itemCode: 207})
	}))
	t.Cleanup(srv.Close)

	sender, err := sms.NewLiveSender(sms.LiveConfig{APIID: "test-api-id", BaseURL: srv.URL})
	require.NoError(t, err)
	err = sender.Send(t.Context(), "+79991234567", "123456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "status_code 207")
	assert.NotContains(t, err.Error(), "79991234567")
	assert.NotContains(t, err.Error(), "+79991234567")
	assert.NotContains(t, err.Error(), "123456")
}

func TestLiveSenderTimeout(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(300 * time.Millisecond):
			writeSMSRU(t, w, smsruReply{status: "OK", code: 100, phone: "79991234567", itemStatus: "OK", itemCode: 100})
		}
	}))
	t.Cleanup(srv.Close)

	sender, err := sms.NewLiveSender(sms.LiveConfig{
		APIID: "test-api-id", BaseURL: srv.URL, Timeout: 40 * time.Millisecond,
	})
	require.NoError(t, err)
	err = sender.Send(t.Context(), "+79991234567", "123456")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "123456")
	assert.NotContains(t, err.Error(), "79991234567")
}

func TestLiveSenderMissingCredentialsDoesNotCallNetwork(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		hits.Add(1)
	}))
	t.Cleanup(srv.Close)

	_, err := sms.NewLiveSender(sms.LiveConfig{BaseURL: srv.URL})
	require.Error(t, err)
	assert.Equal(t, int32(0), hits.Load())
}

type smsruReply struct {
	status     string
	code       int
	phone      string
	itemStatus string
	itemCode   int
}

func writeSMSRU(t *testing.T, w http.ResponseWriter, reply smsruReply) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":      reply.status,
		"status_code": reply.code,
		"sms": map[string]any{
			reply.phone: map[string]any{
				"status": reply.itemStatus, "status_code": reply.itemCode, "sms_id": "000000-1",
			},
		},
	})
}
