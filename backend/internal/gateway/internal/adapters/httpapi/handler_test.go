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
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/billinggrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/calendargrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/contentgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/documentsgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/historygrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/httpapi"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/identitygrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/mediagrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/membershipgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/meteringgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/notificationgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/passportgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/paymentsgrpc"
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
	return newAPIWithIdentity(t, stories, stubIdentity{})
}

func newAPIWithIdentity(t *testing.T, stories httpapi.Stories, identity httpapi.Identity) testAPI {
	t.Helper()
	return newAPIWithBilling(t, stories, identity, stubBilling{})
}

func newAPIWithBilling(t *testing.T, stories httpapi.Stories, identity httpapi.Identity, billing httpapi.Billing) testAPI {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	token, _, err := accesstoken.NewSigner(priv).IssueSession(testUserID, "22222222-2222-4222-8222-222222222222")
	require.NoError(t, err)
	return testAPI{
		handler: httpapi.NewHandler(httpapi.NewServer(stories, identity, stubPassport{}, stubMembership{}, billing, stubMetering{}, stubMedia{}, stubCalendar{}, newStubNotification(), stubPayments{}, stubDocuments{}, stubHistory{}), accesstoken.NewParser(pub), idempotency.NewMemory(), slog.New(slog.DiscardHandler)),
		token:   token,
	}
}

type stubIdentity struct {
	requestErr error
	createErr  error
	refreshErr error
}

func (s stubIdentity) RequestSignInCode(context.Context, string) error { return s.requestErr }

func (s stubIdentity) CreateSession(context.Context, string, string) (identitygrpc.Session, error) {
	if s.createErr != nil {
		return identitygrpc.Session{}, s.createErr
	}
	return identitygrpc.Session{AccessToken: "access", RefreshToken: "refresh", ExpiresIn: 900}, nil
}

func (s stubIdentity) RefreshSession(context.Context, string) (identitygrpc.Session, error) {
	if s.refreshErr != nil {
		return identitygrpc.Session{}, s.refreshErr
	}
	return identitygrpc.Session{AccessToken: "access2", RefreshToken: "refresh2", ExpiresIn: 900}, nil
}

func (stubIdentity) RevokeSession(context.Context, string, string) error { return nil }

func (stubIdentity) PutDevice(context.Context, string, string, string, string) error { return nil }

const testApartmentID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

type stubPassport struct{}

func (stubPassport) CreateApartment(_ context.Context, userID, role string) (passportgrpc.Apartment, error) {
	switch role {
	case "landlord", "tenant", "resident":
	default:
		return passportgrpc.Apartment{}, passportgrpc.ErrInvalidArgument
	}
	return passportgrpc.Apartment{
		ID:     testApartmentID,
		Role:   role,
		Status: "active",
		Members: []passportgrpc.Member{{
			UserID: userID,
			Role:   role,
			Owner:  true,
		}},
	}, nil
}

func (stubPassport) ListApartments(ctx context.Context, userID string) ([]passportgrpc.Apartment, error) {
	apt, err := stubPassport{}.CreateApartment(ctx, userID, "landlord")
	if err != nil {
		return nil, err
	}
	return []passportgrpc.Apartment{apt}, nil
}

func (stubPassport) GetApartment(ctx context.Context, userID, apartmentID string) (passportgrpc.Apartment, error) {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return passportgrpc.Apartment{}, passportgrpc.ErrNotMember
	}
	if apartmentID != testApartmentID {
		return passportgrpc.Apartment{}, passportgrpc.ErrApartmentNotFound
	}
	return stubPassport{}.CreateApartment(ctx, userID, "landlord")
}

const (
	testRoomID      = "11111111-1111-4111-8111-111111111111"
	testApplianceID = "22222222-2222-4222-8222-222222222222"
)

func (stubPassport) CreateRoom(_ context.Context, _, apartmentID, name string) (passportgrpc.Room, error) {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return passportgrpc.Room{}, passportgrpc.ErrNotMember
	}
	if apartmentID != testApartmentID {
		return passportgrpc.Room{}, passportgrpc.ErrNotFound
	}
	if name == "" {
		return passportgrpc.Room{}, passportgrpc.ErrInvalidArgument
	}
	return passportgrpc.Room{ID: testRoomID, Name: name}, nil
}

func (stubPassport) UpdateRoom(_ context.Context, _, apartmentID, roomID, name string) (passportgrpc.Room, error) {
	if apartmentID != testApartmentID || roomID != testRoomID {
		return passportgrpc.Room{}, passportgrpc.ErrNotFound
	}
	return passportgrpc.Room{ID: roomID, Name: name}, nil
}

func (stubPassport) CreateAppliance(_ context.Context, _, apartmentID, name, roomID string) (passportgrpc.Appliance, error) {
	if apartmentID != testApartmentID {
		return passportgrpc.Appliance{}, passportgrpc.ErrNotFound
	}
	return passportgrpc.Appliance{ID: testApplianceID, Name: name, RoomID: roomID}, nil
}

func (stubPassport) UpdateAppliance(_ context.Context, _, apartmentID, applianceID, name, roomID string) (passportgrpc.Appliance, error) {
	if apartmentID != testApartmentID || applianceID != testApplianceID {
		return passportgrpc.Appliance{}, passportgrpc.ErrNotFound
	}
	return passportgrpc.Appliance{ID: applianceID, Name: name, RoomID: roomID}, nil
}

func (stubPassport) ReplaceAppliance(_ context.Context, _, apartmentID, applianceID, name, roomID string) (passportgrpc.Appliance, error) {
	if apartmentID != testApartmentID || applianceID != testApplianceID {
		return passportgrpc.Appliance{}, passportgrpc.ErrNotFound
	}
	return passportgrpc.Appliance{ID: applianceID, Name: name, RoomID: roomID}, nil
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

func TestLandlordApartmentsWithoutTokenIsUnauthorized(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodGet, "/v1/landlord/apartments", nil, false)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, "unauthorized", body["error"].(map[string]any)["code"])
}

func TestPublicAuthRouteRequestsCodeWithoutToken(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, _ := do(t, api, http.MethodPost, "/v1/auth/codes", []byte(`{"phone":"+79991234567"}`), false)

	require.Equal(t, http.StatusAccepted, rec.Code)
}

func TestCreateSessionReturnsTokens(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := doKey(t, api, http.MethodPost, "/v1/auth/sessions", []byte(`{"phone":"+79991234567","code":"123456"}`), false, "login-1")

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "access", body["access_token"])
	assert.Equal(t, "refresh", body["refresh_token"])
	assert.InDelta(t, 900, body["expires_in"], 0)
}

func TestCreateSessionRejectsBadCode(t *testing.T) {
	t.Parallel()
	api := newAPIWithIdentity(t, stubStories{}, stubIdentity{createErr: identitygrpc.ErrUnauthenticated})
	rec, body := doKey(t, api, http.MethodPost, "/v1/auth/sessions", []byte(`{"phone":"+79991234567","code":"000000"}`), false, "login-2")

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, "unauthorized", body["error"].(map[string]any)["code"])
}

func TestLogoutAndDeviceNeedBearer(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, _ := do(t, api, http.MethodDelete, "/v1/auth/sessions/current", nil, true)
	require.Equal(t, http.StatusNoContent, rec.Code)

	rec, _ = doKey(t, api, http.MethodPut, "/v1/me/devices", []byte(`{"platform":"ios","push_token":"abc"}`), true, "dev-1")
	require.Equal(t, http.StatusNoContent, rec.Code)

	rec, _ = doKey(t, api, http.MethodPut, "/v1/me/devices", []byte(`{"platform":"ios","push_token":"abc","timezone":"Europe/Moscow"}`), true, "dev-2")
	require.Equal(t, http.StatusNoContent, rec.Code)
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
	receiptPath := "/v1/apartments/" + testApartmentID + "/payments/2026-12/receipt"
	receiptBody := []byte(`{"content_type":"image/jpeg","byte_size":4}`)
	first, firstBody := doKey(t, api, http.MethodPost, receiptPath, receiptBody, true, "apt-1")
	require.Equal(t, http.StatusOK, first.Code)
	assert.Equal(t, "awaiting_upload", firstBody["status"])

	replay, replayBody := doKey(t, api, http.MethodPost, receiptPath, receiptBody, true, "apt-1")
	require.Equal(t, http.StatusOK, replay.Code)
	assert.Equal(t, firstBody, replayBody)

	conflict, conflictBody := doKey(t, api, http.MethodPost, receiptPath, []byte(`{"content_type":"image/jpeg","byte_size":5}`), true, "apt-1")
	require.Equal(t, http.StatusUnprocessableEntity, conflict.Code)
	assert.Equal(t, "idempotency_key_reused", conflictBody["error"].(map[string]any)["code"])
}

func TestCreateListGetApartment(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})

	created, createdBody := doKey(t, api, http.MethodPost, "/v1/apartments", []byte(`{"role":"resident"}`), true, "create-1")
	require.Equal(t, http.StatusCreated, created.Code)
	assert.Equal(t, testApartmentID, createdBody["id"])
	assert.Equal(t, "resident", createdBody["role"])
	assert.Equal(t, "active", createdBody["status"])

	listed, listedBody := do(t, api, http.MethodGet, "/v1/apartments", nil, true)
	require.Equal(t, http.StatusOK, listed.Code)
	apartments := listedBody["apartments"].([]any)
	require.Len(t, apartments, 1)

	got, gotBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID, nil, true)
	require.Equal(t, http.StatusOK, got.Code)
	assert.Equal(t, testApartmentID, gotBody["id"])
}

func TestGetApartmentWithoutMembershipIsForbidden(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := do(t, api, http.MethodGet, "/v1/apartments/cccccccc-cccc-4ccc-8ccc-cccccccccccc", nil, true)
	require.Equal(t, http.StatusForbidden, rec.Code)
	assert.Equal(t, "not_a_member", body["error"].(map[string]any)["code"])
}

func TestCreateRoomAndAppliance(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})

	created, createdBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/rooms", []byte(`{"name":"Кухня"}`), true, "room-1")
	require.Equal(t, http.StatusCreated, created.Code)
	assert.Equal(t, testRoomID, createdBody["id"])
	assert.Equal(t, "Кухня", createdBody["name"])

	appliance, applianceBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/appliances", []byte(`{"name":"Плита","room_id":"`+testRoomID+`"}`), true, "app-1")
	require.Equal(t, http.StatusCreated, appliance.Code)
	assert.Equal(t, testApplianceID, applianceBody["id"])
	assert.Equal(t, testRoomID, applianceBody["room_id"])

	denied, deniedBody := doKey(t, api, http.MethodPost, "/v1/apartments/cccccccc-cccc-4ccc-8ccc-cccccccccccc/rooms", []byte(`{"name":"Кухня"}`), true, "room-2")
	require.Equal(t, http.StatusForbidden, denied.Code)
	assert.Equal(t, "not_a_member", deniedBody["error"].(map[string]any)["code"])
}

type stubMembership struct{}

func (stubMembership) CreateInvite(_ context.Context, _, _, kind string) (membershipgrpc.Invite, error) {
	if kind == "same_side" {
		return membershipgrpc.Invite{}, membershipgrpc.ErrPremiumRequired
	}
	if kind != "counterparty" {
		return membershipgrpc.Invite{}, membershipgrpc.ErrInvalidArgument
	}
	return membershipgrpc.Invite{Code: "invite-1", Kind: kind, ExpiresAt: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}, nil
}

func (stubMembership) PreviewInvite(_ context.Context, code, _ string) (membershipgrpc.InvitePreview, error) {
	switch code {
	case "expired":
		return membershipgrpc.InvitePreview{}, membershipgrpc.ErrInviteExpired
	case "missing":
		return membershipgrpc.InvitePreview{}, membershipgrpc.ErrInviteNotFound
	default:
		return membershipgrpc.InvitePreview{
			ApartmentID: testApartmentID,
			Role:        "tenant",
			Kind:        "counterparty",
			ExpiresAt:   time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		}, nil
	}
}

func (stubMembership) AcceptInvite(_ context.Context, code, _ string) (membershipgrpc.AcceptResult, error) {
	switch code {
	case "expired":
		return membershipgrpc.AcceptResult{}, membershipgrpc.ErrInviteExpired
	case "missing":
		return membershipgrpc.AcceptResult{}, membershipgrpc.ErrInviteNotFound
	default:
		return membershipgrpc.AcceptResult{ApartmentID: testApartmentID, Role: "tenant", Owner: true}, nil
	}
}

func (stubMembership) TransferOwnership(context.Context, string, string, string) error { return nil }

func (stubMembership) RemoveMember(context.Context, string, string, string) error { return nil }

func (stubMembership) CloseTenantSide(context.Context, string, string) error { return nil }

func (stubMembership) ListUserApartments(context.Context, string) ([]membershipgrpc.UserApartment, error) {
	return nil, nil
}

type stubBilling struct {
	notify error
}

func (stubBilling) GetEntitlement(context.Context, string) (billinggrpc.Entitlement, error) {
	return billinggrpc.Entitlement{Plan: "base", ApartmentLimit: 1, MonthlyPriceRUB: 299}, nil
}

func (stubBilling) SubmitPurchase(_ context.Context, _, store, receipt string) (billinggrpc.Entitlement, error) {
	if store != "app_store" && store != "google_play" {
		return billinggrpc.Entitlement{}, billinggrpc.ErrInvalidArgument
	}
	if receipt == "" {
		return billinggrpc.Entitlement{}, billinggrpc.ErrInvalidArgument
	}
	if receipt == "refuse:one" {
		return billinggrpc.Entitlement{Plan: "base", ApartmentLimit: 1, MonthlyPriceRUB: 299}, nil
	}
	if receipt == "used:one" {
		return billinggrpc.Entitlement{}, billinggrpc.ErrReceiptUsed
	}
	if receipt == "tenant:one" {
		return billinggrpc.Entitlement{}, billinggrpc.ErrTenantCannotPurchase
	}
	return billinggrpc.Entitlement{
		Plan:            "premium",
		ApartmentLimit:  5,
		MonthlyPriceRUB: 299,
		ExpiresAt:       "2027-01-25T16:00:00Z",
	}, nil
}

func (s stubBilling) ApplyStoreNotification(_ context.Context, _ string, _ []byte, secret, _ string) error {
	if s.notify != nil {
		return s.notify
	}
	if secret != "billing-notify-draft" {
		return billinggrpc.ErrNotifyUnauthorized
	}
	return nil
}

func TestCreateInviteAndPremiumRequired(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	created, body := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/invites", []byte(`{"kind":"counterparty"}`), true, "inv-1")
	require.Equal(t, http.StatusCreated, created.Code)
	assert.Equal(t, "invite-1", body["code"])
	assert.Equal(t, "counterparty", body["kind"])
	assert.Equal(t, "kvartirnik://invites/invite-1", body["url"])
	assert.NotContains(t, body, "apartment_id")

	denied, deniedBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/invites", []byte(`{"kind":"same_side"}`), true, "inv-2")
	require.Equal(t, http.StatusForbidden, denied.Code)
	assert.Equal(t, "premium_required", deniedBody["error"].(map[string]any)["code"])
}

func TestGetInvitePreviewMapsExpiryAndMissing(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	preview, body := do(t, api, http.MethodGet, "/v1/invites/invite-1", nil, true)
	require.Equal(t, http.StatusOK, preview.Code)
	assert.Equal(t, testApartmentID, body["apartment_id"])
	assert.Equal(t, "tenant", body["role"])
	assert.Equal(t, "counterparty", body["kind"])
	assert.NotContains(t, body, "members")
	assert.NotContains(t, body, "rooms")

	expired, expiredBody := do(t, api, http.MethodGet, "/v1/invites/expired", nil, true)
	require.Equal(t, http.StatusGone, expired.Code)
	assert.Equal(t, "invite_expired", expiredBody["error"].(map[string]any)["code"])
	assert.NotContains(t, expiredBody, "apartment_id")

	missing, missingBody := do(t, api, http.MethodGet, "/v1/invites/missing", nil, true)
	require.Equal(t, http.StatusNotFound, missing.Code)
	assert.Equal(t, "not_found", missingBody["error"].(map[string]any)["code"])

	anon, anonBody := do(t, api, http.MethodGet, "/v1/invites/invite-1", nil, false)
	require.Equal(t, http.StatusUnauthorized, anon.Code)
	assert.Equal(t, "unauthorized", anonBody["error"].(map[string]any)["code"])
}

func TestAcceptInviteMapsExpiryAndMissing(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	expired, expiredBody := doKey(t, api, http.MethodPost, "/v1/invites/expired/acceptance", []byte(`{}`), true, "acc-1")
	require.Equal(t, http.StatusGone, expired.Code)
	assert.Equal(t, "invite_expired", expiredBody["error"].(map[string]any)["code"])

	missing, missingBody := doKey(t, api, http.MethodPost, "/v1/invites/missing/acceptance", []byte(`{}`), true, "acc-2")
	require.Equal(t, http.StatusNotFound, missing.Code)
	assert.Equal(t, "not_found", missingBody["error"].(map[string]any)["code"])
}

func TestCloseTenantSideReturnsNoContent(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, _ := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/tenant-side/closure", nil, true, "close-1")
	require.Equal(t, http.StatusNoContent, rec.Code)
}

func TestGetEntitlementAndPurchase(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})

	got, body := do(t, api, http.MethodGet, "/v1/me/entitlement", nil, true)
	require.Equal(t, http.StatusOK, got.Code)
	assert.Equal(t, "base", body["plan"])
	assert.Equal(t, 1, int(body["apartment_limit"].(float64)))
	assert.Equal(t, 299, int(body["monthly_price_rub"].(float64)))
	assert.Nil(t, body["expires_at"])

	bought, boughtBody := doKey(t, api, http.MethodPost, "/v1/billing/purchases", []byte(`{"store":"app_store","receipt":"ok:one"}`), true, "buy-1")
	require.Equal(t, http.StatusOK, bought.Code)
	assert.Equal(t, "premium", boughtBody["plan"])
	assert.Equal(t, 5, int(boughtBody["apartment_limit"].(float64)))
	assert.Equal(t, "2027-01-25T16:00:00Z", boughtBody["expires_at"])

	refused, refusedBody := doKey(t, api, http.MethodPost, "/v1/billing/purchases", []byte(`{"store":"google_play","receipt":"refuse:one"}`), true, "buy-2")
	require.Equal(t, http.StatusOK, refused.Code)
	assert.Equal(t, "base", refusedBody["plan"])

	used, usedBody := doKey(t, api, http.MethodPost, "/v1/billing/purchases", []byte(`{"store":"app_store","receipt":"used:one"}`), true, "buy-3")
	require.Equal(t, http.StatusConflict, used.Code)
	assert.Equal(t, "conflict", usedBody["error"].(map[string]any)["code"])

	denied, deniedBody := doKey(t, api, http.MethodPost, "/v1/billing/purchases", []byte(`{"store":"app_store","receipt":"tenant:one"}`), true, "buy-4")
	require.Equal(t, http.StatusForbidden, denied.Code)
	assert.Equal(t, "tenant_cannot_purchase", deniedBody["error"].(map[string]any)["code"])
}

func TestBillingWithoutTokenIsUnauthorized(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	got, gotBody := do(t, api, http.MethodGet, "/v1/me/entitlement", nil, false)
	require.Equal(t, http.StatusUnauthorized, got.Code)
	assert.Equal(t, "unauthorized", gotBody["error"].(map[string]any)["code"])

	bought, boughtBody := doKey(t, api, http.MethodPost, "/v1/billing/purchases", []byte(`{"store":"app_store","receipt":"ok:one"}`), false, "buy-anon")
	require.Equal(t, http.StatusUnauthorized, bought.Code)
	assert.Equal(t, "unauthorized", boughtBody["error"].(map[string]any)["code"])
}

func TestStoreNotificationsArePublicAndMapErrors(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	apple := []byte(`{"signedPayload":"{\"notificationUUID\":\"n-1\",\"notificationType\":\"DID_RENEW\",\"receipt\":\"ok:one\"}"}`)
	google := []byte(`{"message":{"data":"e30=","messageId":"m-1"}}`)

	accepted, _ := doNotify(t, api, "/v1/billing/notifications/app-store", apple, "billing-notify-draft")
	require.Equal(t, http.StatusNoContent, accepted.Code)

	play, _ := doNotify(t, api, "/v1/billing/notifications/google-play", google, "billing-notify-draft")
	require.Equal(t, http.StatusNoContent, play.Code)

	missing, missingBody := doNotify(t, api, "/v1/billing/notifications/app-store", apple, "")
	require.Equal(t, http.StatusUnauthorized, missing.Code)
	assert.Equal(t, "unauthorized", missingBody["error"].(map[string]any)["code"])

	wrong, wrongBody := doNotify(t, api, "/v1/billing/notifications/google-play", google, "other")
	require.Equal(t, http.StatusUnauthorized, wrong.Code)
	assert.Equal(t, "unauthorized", wrongBody["error"].(map[string]any)["code"])

	bad, badBody := doNotify(t, api, "/v1/billing/notifications/app-store", []byte(`{}`), "billing-notify-draft")
	require.Equal(t, http.StatusBadRequest, bad.Code)
	assert.Equal(t, "bad_request", badBody["error"].(map[string]any)["code"])

	invalidAPI := newAPIWithBilling(t, stubStories{}, stubIdentity{}, stubBilling{notify: billinggrpc.ErrInvalidArgument})
	invalid, invalidBody := doNotify(t, invalidAPI, "/v1/billing/notifications/app-store", apple, "billing-notify-draft")
	require.Equal(t, http.StatusBadRequest, invalid.Code)
	assert.Equal(t, "bad_request", invalidBody["error"].(map[string]any)["code"])

	downAPI := newAPIWithBilling(t, stubStories{}, stubIdentity{}, stubBilling{notify: billinggrpc.ErrStoreUnavailable})
	down, downBody := doNotify(t, downAPI, "/v1/billing/notifications/google-play", google, "billing-notify-draft")
	require.Equal(t, http.StatusServiceUnavailable, down.Code)
	assert.Equal(t, "unavailable", downBody["error"].(map[string]any)["code"])
}

func doNotify(t *testing.T, api testAPI, path string, body []byte, secret string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if secret != "" {
		req.Header.Set("X-Store-Notify-Secret", secret)
	}
	rec := httptest.NewRecorder()
	api.handler.ServeHTTP(rec, req)
	var parsed map[string]any
	if rec.Body.Len() > 0 {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &parsed), rec.Body.String())
	}
	return rec, parsed
}

func TestCreateApartmentInvalidRoleIsBadRequest(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})
	rec, body := doKey(t, api, http.MethodPost, "/v1/apartments", []byte(`{"role":"AAA"}`), true, "create-bad-role")
	require.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "bad_request", body["error"].(map[string]any)["code"])
}

const (
	testMeterID  = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	testObjectID = "ffffffff-ffff-4fff-8fff-ffffffffffff"
)

type stubMetering struct{}

func (stubMetering) ListMeters(_ context.Context, _, apartmentID string) ([]meteringgrpc.Meter, error) {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return nil, meteringgrpc.ErrNotMember
	}
	return []meteringgrpc.Meter{
		{ID: testMeterID, Kind: "electricity"},
		{ID: "dddddddd-dddd-4ddd-8ddd-dddddddddddd", Kind: "custom", Name: "отопление"},
	}, nil
}

func (stubMetering) CreateMeter(_ context.Context, _, apartmentID, kind, name string) (meteringgrpc.Meter, error) {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return meteringgrpc.Meter{}, meteringgrpc.ErrNotMember
	}
	if kind == "custom" && name == "" {
		return meteringgrpc.Meter{}, meteringgrpc.ErrInvalidArgument
	}
	return meteringgrpc.Meter{ID: testMeterID, Kind: kind, Name: name}, nil
}

func (stubMetering) ListReadings(_ context.Context, _, apartmentID, meterID string) ([]meteringgrpc.Reading, error) {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return nil, meteringgrpc.ErrNotMember
	}
	if meterID != testMeterID {
		return nil, meteringgrpc.ErrNotFound
	}
	return []meteringgrpc.Reading{{
		MeterID: testMeterID, Month: "2026-12", Value: 10, ReadOn: "2026-12-01", Status: "committed",
	}}, nil
}

func (stubMetering) GetReading(_ context.Context, _, apartmentID, meterID, month string) (meteringgrpc.Reading, error) {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return meteringgrpc.Reading{}, meteringgrpc.ErrNotMember
	}
	if meterID != testMeterID || month != "2026-12" {
		return meteringgrpc.Reading{}, meteringgrpc.ErrNotFound
	}
	return meteringgrpc.Reading{
		MeterID: testMeterID, Month: month, Value: 10, ReadOn: "2026-12-01", Status: "committed",
	}, nil
}

func (stubMetering) PutReading(
	_ context.Context,
	_, apartmentID, meterID, month string,
	value float64,
	readOn string,
	photo *meteringgrpc.PhotoIntent,
) (meteringgrpc.WriteResult, error) {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return meteringgrpc.WriteResult{}, meteringgrpc.ErrNotMember
	}
	if meterID != testMeterID {
		return meteringgrpc.WriteResult{}, meteringgrpc.ErrNotFound
	}
	if photo != nil && photo.ContentType == "application/pdf" {
		return meteringgrpc.WriteResult{}, meteringgrpc.ErrInvalidArgument
	}
	reading := meteringgrpc.Reading{
		MeterID: meterID, Month: month, Value: value, ReadOn: readOn, Status: "committed",
	}
	if photo == nil {
		return meteringgrpc.WriteResult{Reading: reading}, nil
	}
	reading.Status = "awaiting_upload"
	reading.PhotoObjectID = testObjectID
	return meteringgrpc.WriteResult{
		Reading: reading,
		Upload: &meteringgrpc.PresignedUpload{
			Method: "PUT", URL: "http://127.0.0.1:9000/media/objects/" + testObjectID,
			Headers: map[string]string{"Content-Type": photo.ContentType}, ExpiresAt: "2026-12-24T12:00:00Z",
		},
	}, nil
}

type stubMedia struct{}

func (stubMedia) CompleteObject(_ context.Context, _, objectID string) (mediagrpc.Completion, error) {
	if objectID == "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" {
		return mediagrpc.Completion{}, mediagrpc.ErrNotMember
	}
	if objectID != testObjectID {
		return mediagrpc.Completion{}, mediagrpc.ErrNotFound
	}
	return mediagrpc.Completion{ObjectID: objectID, Status: "committed"}, nil
}

func (stubMedia) DownloadObject(_ context.Context, _, objectID string) (mediagrpc.Download, error) {
	if objectID == "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" {
		return mediagrpc.Download{}, mediagrpc.ErrNotMember
	}
	if objectID != testObjectID {
		return mediagrpc.Download{}, mediagrpc.ErrNotFound
	}
	return mediagrpc.Download{ContentType: "image/jpeg", Body: []byte{0xff, 0xd8, 0xff, 0x01}}, nil
}

const testTaskID = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"

type stubCalendar struct{}

func calendarAccess(apartmentID string) error {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return calendargrpc.ErrNotMember
	}
	if apartmentID != testApartmentID {
		return calendargrpc.ErrApartmentNotFound
	}
	return nil
}

func (stubCalendar) ListTasks(_ context.Context, _, apartmentID, month string) ([]calendargrpc.Task, error) {
	if err := calendarAccess(apartmentID); err != nil {
		return nil, err
	}
	if month != "" && month != "2026-12" {
		return nil, calendargrpc.ErrInvalidArgument
	}
	return []calendargrpc.Task{{
		ID: testTaskID, Kind: "payment", Status: "open", Month: "2026-12", DueOn: "2026-12-31",
	}}, nil
}

func (stubCalendar) CreateMaintenanceTask(_ context.Context, _, apartmentID, title, dueOn string) (calendargrpc.Task, error) {
	if err := calendarAccess(apartmentID); err != nil {
		return calendargrpc.Task{}, err
	}
	if title == "" || dueOn == "" {
		return calendargrpc.Task{}, calendargrpc.ErrInvalidArgument
	}
	return calendargrpc.Task{
		ID: testTaskID, Kind: "maintenance", Status: "open", Month: "2026-12", DueOn: dueOn, Title: title,
	}, nil
}

func (stubCalendar) CompleteMaintenanceTask(_ context.Context, _, apartmentID, taskID string) (calendargrpc.Task, error) {
	if err := calendarAccess(apartmentID); err != nil {
		return calendargrpc.Task{}, err
	}
	if taskID != testTaskID {
		return calendargrpc.Task{}, calendargrpc.ErrApartmentNotFound
	}
	return calendargrpc.Task{
		ID: testTaskID, Kind: "maintenance", Status: "closed", Month: "2026-12", DueOn: "2026-12-15", Title: "boiler",
	}, nil
}

const (
	testDocumentID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	testHistoryID  = "99999999-9999-4999-8999-999999999999"
)

type stubPayments struct{}

func paymentAccess(apartmentID, month string) error {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return paymentsgrpc.ErrNotMember
	}
	if month != "2026-12" {
		return paymentsgrpc.ErrInvalidArgument
	}
	return nil
}

func (stubPayments) GetPayment(_ context.Context, _, apartmentID, month string) (paymentsgrpc.Payment, error) {
	if err := paymentAccess(apartmentID, month); err != nil {
		return paymentsgrpc.Payment{}, err
	}
	return paymentsgrpc.Payment{Month: month, Status: "open"}, nil
}

func (stubPayments) AttachReceipt(_ context.Context, _, apartmentID, month, contentType string, byteSize int64) (paymentsgrpc.WriteResult, error) {
	if err := paymentAccess(apartmentID, month); err != nil {
		return paymentsgrpc.WriteResult{}, err
	}
	if contentType == "" || byteSize < 1 {
		return paymentsgrpc.WriteResult{}, paymentsgrpc.ErrInvalidArgument
	}
	return paymentsgrpc.WriteResult{
		Status: "awaiting_upload",
		Upload: &paymentsgrpc.PresignedUpload{
			Method: "PUT", URL: "http://127.0.0.1:9000/media/objects/" + testObjectID,
			Headers: map[string]string{"Content-Type": contentType}, ExpiresAt: "2026-12-24T12:00:00Z",
		},
	}, nil
}

func (stubPayments) SubmitPayment(_ context.Context, _, apartmentID, month string) (paymentsgrpc.Payment, error) {
	if err := paymentAccess(apartmentID, month); err != nil {
		return paymentsgrpc.Payment{}, err
	}
	if apartmentID == testApartmentID {
		return paymentsgrpc.Payment{}, paymentsgrpc.ErrTwoSides
	}
	return paymentsgrpc.Payment{Month: month, Status: "confirmed"}, nil
}

func (stubPayments) ConfirmPayment(_ context.Context, _, apartmentID, month string) (paymentsgrpc.Payment, error) {
	if err := paymentAccess(apartmentID, month); err != nil {
		return paymentsgrpc.Payment{}, err
	}
	return paymentsgrpc.Payment{Month: month, Status: "confirmed"}, nil
}

type stubDocuments struct{}

func documentAccess(apartmentID string) error {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return documentsgrpc.ErrNotMember
	}
	return nil
}

func (stubDocuments) ListDocuments(_ context.Context, _, apartmentID string) ([]documentsgrpc.Document, error) {
	if err := documentAccess(apartmentID); err != nil {
		return nil, err
	}
	return []documentsgrpc.Document{{
		ID: testDocumentID, Title: "warranty", Type: "warranty", Visibility: "both_sides", Status: "available",
	}}, nil
}

func (stubDocuments) CreateDocument(
	_ context.Context,
	_, apartmentID, title, typ, visibility, expiresOn, contentType string,
	byteSize int64,
) (documentsgrpc.WriteResult, error) {
	if err := documentAccess(apartmentID); err != nil {
		return documentsgrpc.WriteResult{}, err
	}
	if title == "" || typ == "" || contentType == "" || byteSize < 1 {
		return documentsgrpc.WriteResult{}, documentsgrpc.ErrInvalidArgument
	}
	if visibility == "" {
		visibility = "both_sides"
	}
	return documentsgrpc.WriteResult{
		Document: documentsgrpc.Document{
			ID: testDocumentID, Title: title, Type: typ, Visibility: visibility, ExpiresOn: expiresOn, Status: "awaiting_upload",
		},
		Upload: &documentsgrpc.PresignedUpload{
			Method: "PUT", URL: "http://127.0.0.1:9000/media/objects/" + testObjectID,
			Headers: map[string]string{"Content-Type": contentType}, ExpiresAt: "2026-12-24T12:00:00Z",
		},
	}, nil
}

func (stubDocuments) DeleteDocument(_ context.Context, _, apartmentID, documentID string) error {
	if err := documentAccess(apartmentID); err != nil {
		return err
	}
	if documentID != testDocumentID {
		return documentsgrpc.ErrNotFound
	}
	return nil
}

type stubHistory struct{}

func (stubHistory) ListHistory(_ context.Context, _, apartmentID string) ([]historygrpc.Entry, error) {
	if apartmentID == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return nil, historygrpc.ErrNotMember
	}
	if apartmentID == "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb" {
		return nil, historygrpc.ErrPremiumRequired
	}
	return []historygrpc.Entry{{
		ID: testHistoryID, Kind: "appliance_replaced", At: "2026-12-24T12:00:00Z", Text: "Замена техники: boiler",
	}}, nil
}

type stubNotification struct {
	mu    sync.Mutex
	prefs notificationgrpc.Preferences
}

func newStubNotification() *stubNotification {
	return &stubNotification{prefs: notificationgrpc.Preferences{
		Readings: true, Payments: true, Maintenance: true, DocumentDeadlines: true,
	}}
}

func (s *stubNotification) GetPreferences(context.Context, string) (notificationgrpc.Preferences, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prefs, nil
}

func (s *stubNotification) UpdatePreferences(_ context.Context, _ string, patch notificationgrpc.Patch) (notificationgrpc.Preferences, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if patch.Readings != nil {
		s.prefs.Readings = *patch.Readings
	}
	if patch.Payments != nil {
		s.prefs.Payments = *patch.Payments
	}
	if patch.Maintenance != nil {
		s.prefs.Maintenance = *patch.Maintenance
	}
	if patch.DocumentDeadlines != nil {
		s.prefs.DocumentDeadlines = *patch.DocumentDeadlines
	}
	return s.prefs, nil
}

func TestMetersAndReadings(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})

	listed, listedBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID+"/meters", nil, true)
	require.Equal(t, http.StatusOK, listed.Code)
	meters, ok := listedBody["meters"].([]any)
	require.True(t, ok)
	require.Len(t, meters, 2)

	created, createdBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/meters", []byte(`{"kind":"custom","name":"отопление"}`), true, "meter-1")
	require.Equal(t, http.StatusCreated, created.Code)
	assert.Equal(t, testMeterID, createdBody["id"])
	assert.Equal(t, "отопление", createdBody["name"])

	denied, deniedBody := do(t, api, http.MethodGet, "/v1/apartments/cccccccc-cccc-4ccc-8ccc-cccccccccccc/meters", nil, true)
	require.Equal(t, http.StatusForbidden, denied.Code)
	assert.Equal(t, "not_a_member", deniedBody["error"].(map[string]any)["code"])

	put, putBody := doKey(t, api, http.MethodPut, "/v1/apartments/"+testApartmentID+"/meters/"+testMeterID+"/readings/2026-12", []byte(`{"value":12.5,"read_on":"2026-12-02"}`), true, "read-1")
	require.Equal(t, http.StatusOK, put.Code)
	reading := putBody["reading"].(map[string]any)
	assert.Equal(t, "committed", reading["status"])
	assert.InDelta(t, 12.5, reading["value"], 0)

	photo, photoBody := doKey(t, api, http.MethodPut, "/v1/apartments/"+testApartmentID+"/meters/"+testMeterID+"/readings/2026-12", []byte(`{"value":13,"read_on":"2026-12-03","photo":{"content_type":"image/jpeg","byte_size":4}}`), true, "read-2")
	require.Equal(t, http.StatusOK, photo.Code)
	awaiting := photoBody["reading"].(map[string]any)
	assert.Equal(t, "awaiting_upload", awaiting["status"])
	require.NotNil(t, photoBody["upload"])

	got, gotBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID+"/meters/"+testMeterID+"/readings/2026-12", nil, true)
	require.Equal(t, http.StatusOK, got.Code)
	assert.Equal(t, "committed", gotBody["status"])
}

func TestObjectDownloadAndCompletion(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/objects/"+testObjectID, http.NoBody)
	req.Header.Set("Authorization", "Bearer "+api.token)
	rec := httptest.NewRecorder()
	api.handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "image/jpeg", rec.Header().Get("Content-Type"))
	assert.Equal(t, []byte{0xff, 0xd8, 0xff, 0x01}, rec.Body.Bytes())

	missing, missingBody := do(t, api, http.MethodGet, "/v1/objects/bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", nil, true)
	require.Equal(t, http.StatusNotFound, missing.Code)
	assert.Equal(t, "not_found", missingBody["error"].(map[string]any)["code"])

	done, doneBody := doKey(t, api, http.MethodPost, "/v1/objects/"+testObjectID+"/completion", nil, true, "obj-1")
	require.Equal(t, http.StatusOK, done.Code)
	assert.Equal(t, "committed", doneBody["status"])
}

func TestCalendarTasks(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})

	listed, listedBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID+"/tasks?month=2026-12", nil, true)
	require.Equal(t, http.StatusOK, listed.Code)
	tasks, ok := listedBody["tasks"].([]any)
	require.True(t, ok)
	require.Len(t, tasks, 1)
	assert.Equal(t, "payment", tasks[0].(map[string]any)["kind"])
	assert.Equal(t, "2026-12-31", tasks[0].(map[string]any)["due_on"])

	created, createdBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/tasks", []byte(`{"title":"boiler","due_on":"2026-12-15"}`), true, "task-1")
	require.Equal(t, http.StatusCreated, created.Code)
	assert.Equal(t, "maintenance", createdBody["kind"])
	assert.Equal(t, "boiler", createdBody["title"])
	assert.Equal(t, "2026-12-15", createdBody["due_on"])

	denied, deniedBody := do(t, api, http.MethodGet, "/v1/apartments/cccccccc-cccc-4ccc-8ccc-cccccccccccc/tasks", nil, true)
	require.Equal(t, http.StatusForbidden, denied.Code)
	assert.Equal(t, "not_a_member", deniedBody["error"].(map[string]any)["code"])

	missing, missingBody := do(t, api, http.MethodGet, "/v1/apartments/bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb/tasks", nil, true)
	require.Equal(t, http.StatusNotFound, missing.Code)
	assert.Equal(t, "not_found", missingBody["error"].(map[string]any)["code"])

	badMonth, badMonthBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID+"/tasks?month=2026-13", nil, true)
	require.Equal(t, http.StatusBadRequest, badMonth.Code)
	assert.Equal(t, "bad_request", badMonthBody["error"].(map[string]any)["code"])

	noToken, noTokenBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID+"/tasks", nil, false)
	require.Equal(t, http.StatusUnauthorized, noToken.Code)
	assert.Equal(t, "unauthorized", noTokenBody["error"].(map[string]any)["code"])
}

func TestNotificationPreferences(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})

	got, gotBody := do(t, api, http.MethodGet, "/v1/me/notification-preferences", nil, true)
	require.Equal(t, http.StatusOK, got.Code)
	assert.Equal(t, true, gotBody["readings"])
	assert.Equal(t, true, gotBody["payments"])
	assert.Equal(t, true, gotBody["maintenance"])
	assert.Equal(t, true, gotBody["document_deadlines"])

	patched, patchedBody := do(t, api, http.MethodPatch, "/v1/me/notification-preferences", []byte(`{"readings":false}`), true)
	require.Equal(t, http.StatusOK, patched.Code)
	assert.Equal(t, false, patchedBody["readings"])
	assert.Equal(t, true, patchedBody["payments"])

	again, againBody := do(t, api, http.MethodGet, "/v1/me/notification-preferences", nil, true)
	require.Equal(t, http.StatusOK, again.Code)
	assert.Equal(t, false, againBody["readings"])
	assert.Equal(t, true, againBody["payments"])

	noToken, noTokenBody := do(t, api, http.MethodGet, "/v1/me/notification-preferences", nil, false)
	require.Equal(t, http.StatusUnauthorized, noToken.Code)
	assert.Equal(t, "unauthorized", noTokenBody["error"].(map[string]any)["code"])

	empty, emptyBody := do(t, api, http.MethodPatch, "/v1/me/notification-preferences", []byte(`null`), true)
	require.Equal(t, http.StatusBadRequest, empty.Code)
	assert.Equal(t, "bad_request", emptyBody["error"].(map[string]any)["code"])
}

func TestPaymentsDocumentsAndHistory(t *testing.T) {
	t.Parallel()
	api := newAPI(t, stubStories{})

	got, gotBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID+"/payments/2026-12", nil, true)
	require.Equal(t, http.StatusOK, got.Code)
	assert.Equal(t, "open", gotBody["status"])

	receipt, receiptBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/payments/2026-12/receipt", []byte(`{"content_type":"application/pdf","byte_size":4}`), true, "pay-1")
	require.Equal(t, http.StatusOK, receipt.Code)
	assert.Equal(t, "awaiting_upload", receiptBody["status"])
	require.NotNil(t, receiptBody["upload"])

	deniedPay, deniedPayBody := do(t, api, http.MethodGet, "/v1/apartments/cccccccc-cccc-4ccc-8ccc-cccccccccccc/payments/2026-12", nil, true)
	require.Equal(t, http.StatusForbidden, deniedPay.Code)
	assert.Equal(t, "not_a_member", deniedPayBody["error"].(map[string]any)["code"])

	twoSides, twoSidesBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/payments/2026-12/submission", nil, true, "pay-2")
	require.Equal(t, http.StatusConflict, twoSides.Code)
	assert.Equal(t, "conflict", twoSidesBody["error"].(map[string]any)["code"])

	confirmed, confirmedBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/payments/2026-12/confirmation", nil, true, "pay-3")
	require.Equal(t, http.StatusOK, confirmed.Code)
	assert.Equal(t, "confirmed", confirmedBody["status"])

	listed, listedBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID+"/documents", nil, true)
	require.Equal(t, http.StatusOK, listed.Code)
	docs, ok := listedBody["documents"].([]any)
	require.True(t, ok)
	require.Len(t, docs, 1)
	assert.Equal(t, "warranty", docs[0].(map[string]any)["title"])

	created, createdBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/documents", []byte(`{"title":"lease","type":"contract","file":{"content_type":"application/pdf","byte_size":8}}`), true, "doc-1")
	require.Equal(t, http.StatusCreated, created.Code)
	assert.Equal(t, "lease", createdBody["document"].(map[string]any)["title"])
	require.NotNil(t, createdBody["upload"])

	deleted, _ := doKey(t, api, http.MethodDelete, "/v1/apartments/"+testApartmentID+"/documents/"+testDocumentID, nil, true, "doc-2")
	require.Equal(t, http.StatusNoContent, deleted.Code)

	feed, feedBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID+"/history", nil, true)
	require.Equal(t, http.StatusOK, feed.Code)
	entries, ok := feedBody["entries"].([]any)
	require.True(t, ok)
	require.Len(t, entries, 1)
	assert.Equal(t, "appliance_replaced", entries[0].(map[string]any)["kind"])

	base, baseBody := do(t, api, http.MethodGet, "/v1/apartments/bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb/history", nil, true)
	require.Equal(t, http.StatusForbidden, base.Code)
	assert.Equal(t, "premium_required", baseBody["error"].(map[string]any)["code"])

	replaced, replacedBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/appliances/"+testApplianceID+"/replacement", []byte(`{"name":"new boiler"}`), true, "rep-1")
	require.Equal(t, http.StatusOK, replaced.Code)
	assert.Equal(t, "new boiler", replacedBody["name"])

	closed, closedBody := doKey(t, api, http.MethodPost, "/v1/apartments/"+testApartmentID+"/tasks/"+testTaskID+"/completion", nil, true, "done-1")
	require.Equal(t, http.StatusOK, closed.Code)
	assert.Equal(t, "closed", closedBody["status"])

	noToken, noTokenBody := do(t, api, http.MethodGet, "/v1/apartments/"+testApartmentID+"/history", nil, false)
	require.Equal(t, http.StatusUnauthorized, noToken.Code)
	assert.Equal(t, "unauthorized", noTokenBody["error"].(map[string]any)["code"])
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
