package httpapi_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/httpapi"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/membershipgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/meteringgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/paymentsgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/idempotency"
)

const (
	landlordAptA  = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	landlordAptB  = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	tenantOnlyApt = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	residentApt   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	meterA1       = "11111111-1111-4111-8111-111111111111"
	meterA2       = "22222222-2222-4222-8222-222222222222"
	meterB1       = "33333333-3333-4333-8333-333333333333"
	frozenMonth   = "2026-12"
	otherMonth    = "2026-11"
)

type frozenClock struct{ now time.Time }

func (c frozenClock) Now() time.Time { return c.now }

type boardMembership struct {
	rows []membershipgrpc.UserApartment
}

func (m boardMembership) CreateInvite(context.Context, string, string, string) (membershipgrpc.Invite, error) {
	return membershipgrpc.Invite{}, nil
}

func (boardMembership) PreviewInvite(context.Context, string, string) (membershipgrpc.InvitePreview, error) {
	return membershipgrpc.InvitePreview{}, nil
}

func (boardMembership) AcceptInvite(context.Context, string, string) (membershipgrpc.AcceptResult, error) {
	return membershipgrpc.AcceptResult{}, nil
}

func (boardMembership) TransferOwnership(context.Context, string, string, string) error { return nil }

func (boardMembership) RemoveMember(context.Context, string, string, string) error { return nil }

func (boardMembership) CloseTenantSide(context.Context, string, string) error { return nil }

func (m boardMembership) ListUserApartments(context.Context, string) ([]membershipgrpc.UserApartment, error) {
	return m.rows, nil
}

type boardMetering struct {
	meters   map[string][]meteringgrpc.Meter
	readings map[string]meteringgrpc.Reading
}

func (m boardMetering) ListMeters(_ context.Context, _, apartmentID string) ([]meteringgrpc.Meter, error) {
	return m.meters[apartmentID], nil
}

func (boardMetering) CreateMeter(context.Context, string, string, string, string) (meteringgrpc.Meter, error) {
	return meteringgrpc.Meter{}, nil
}

func (boardMetering) ListReadings(context.Context, string, string, string) ([]meteringgrpc.Reading, error) {
	return nil, nil
}

func (m boardMetering) GetReading(_ context.Context, _, apartmentID, meterID, month string) (meteringgrpc.Reading, error) {
	got, ok := m.readings[apartmentID+"/"+meterID+"/"+month]
	if !ok {
		return meteringgrpc.Reading{}, meteringgrpc.ErrNotFound
	}
	return got, nil
}

func (boardMetering) PutReading(context.Context, string, string, string, string, float64, string, *meteringgrpc.PhotoIntent) (meteringgrpc.WriteResult, error) {
	return meteringgrpc.WriteResult{}, nil
}

type boardPayments struct {
	status map[string]string
}

func (p boardPayments) GetPayment(_ context.Context, _, apartmentID, month string) (paymentsgrpc.Payment, error) {
	status := p.status[apartmentID+"/"+month]
	if status == "" {
		status = "open"
	}
	return paymentsgrpc.Payment{Month: month, Status: status}, nil
}

func (boardPayments) AttachReceipt(context.Context, string, string, string, string, int64) (paymentsgrpc.WriteResult, error) {
	return paymentsgrpc.WriteResult{}, nil
}

func (boardPayments) SubmitPayment(context.Context, string, string, string) (paymentsgrpc.Payment, error) {
	return paymentsgrpc.Payment{}, nil
}

func (boardPayments) ConfirmPayment(context.Context, string, string, string) (paymentsgrpc.Payment, error) {
	return paymentsgrpc.Payment{}, nil
}

func newBoardAPI(t *testing.T, membership httpapi.Membership, metering httpapi.Metering, payments httpapi.Payments, clock httpapi.Clock) testAPI {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	token, _, err := accesstoken.NewSigner(priv).IssueSession(testUserID, "22222222-2222-4222-8222-222222222222")
	require.NoError(t, err)
	server := httpapi.NewServerWithClock(
		stubStories{}, stubIdentity{}, stubPassport{}, membership, stubBilling{},
		metering, stubMedia{}, stubCalendar{}, newStubNotification(), payments,
		stubDocuments{}, stubHistory{}, clock,
	)
	return testAPI{
		handler: httpapi.NewHandler(server, accesstoken.NewParser(pub), idempotency.NewMemory(), slog.New(slog.DiscardHandler)),
		token:   token,
	}
}

func TestLandlordBoardListsManagedApartmentsWithMonthFlags(t *testing.T) {
	t.Parallel()
	api := newBoardAPI(t, boardMembership{rows: []membershipgrpc.UserApartment{
		{ApartmentID: landlordAptA, Role: "landlord", Owner: true},
		{ApartmentID: landlordAptB, Role: "landlord", Owner: true},
		{ApartmentID: tenantOnlyApt, Role: "tenant", Owner: true},
		{ApartmentID: residentApt, Role: "resident", Owner: true},
	}}, boardMetering{
		meters: map[string][]meteringgrpc.Meter{
			landlordAptA: {{ID: meterA1, Kind: "electricity"}, {ID: meterA2, Kind: "cold_water"}},
			landlordAptB: {{ID: meterB1, Kind: "electricity"}},
			residentApt:  {},
		},
		readings: map[string]meteringgrpc.Reading{
			landlordAptA + "/" + meterA1 + "/" + frozenMonth: {MeterID: meterA1, Month: frozenMonth, Status: "committed"},
			landlordAptA + "/" + meterA2 + "/" + frozenMonth: {MeterID: meterA2, Month: frozenMonth, Status: "committed"},
			landlordAptB + "/" + meterB1 + "/" + otherMonth:  {MeterID: meterB1, Month: otherMonth, Status: "committed"},
		},
	}, boardPayments{status: map[string]string{
		landlordAptA + "/" + frozenMonth: "confirmed",
		landlordAptB + "/" + frozenMonth: "receipt_attached",
		residentApt + "/" + frozenMonth:  "confirmed",
	}}, frozenClock{now: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)})

	rec, body := do(t, api, http.MethodGet, "/v1/landlord/apartments", nil, true)
	require.Equal(t, http.StatusOK, rec.Code)
	rows, ok := body["apartments"].([]any)
	require.True(t, ok)
	require.Len(t, rows, 3)

	byID := map[string]map[string]any{}
	for _, row := range rows {
		item := row.(map[string]any)
		byID[item["apartment_id"].(string)] = item
	}
	require.Contains(t, byID, landlordAptA)
	require.Contains(t, byID, landlordAptB)
	require.Contains(t, byID, residentApt)
	assert.NotContains(t, byID, tenantOnlyApt)

	assert.Equal(t, "landlord", byID[landlordAptA]["role"])
	assert.Equal(t, frozenMonth, byID[landlordAptA]["month"])
	assert.Equal(t, true, byID[landlordAptA]["readings_complete"])
	assert.Equal(t, true, byID[landlordAptA]["payment_confirmed"])

	assert.Equal(t, "landlord", byID[landlordAptB]["role"])
	assert.Equal(t, false, byID[landlordAptB]["readings_complete"])
	assert.Equal(t, false, byID[landlordAptB]["payment_confirmed"])

	assert.Equal(t, "resident", byID[residentApt]["role"])
	assert.Equal(t, true, byID[residentApt]["readings_complete"])
	assert.Equal(t, true, byID[residentApt]["payment_confirmed"])
}

func TestLandlordBoardUsesQueryMonthAndRejectsInvalidMonth(t *testing.T) {
	t.Parallel()
	api := newBoardAPI(t, boardMembership{rows: []membershipgrpc.UserApartment{
		{ApartmentID: landlordAptB, Role: "landlord", Owner: true},
	}}, boardMetering{
		meters: map[string][]meteringgrpc.Meter{
			landlordAptB: {{ID: meterB1, Kind: "electricity"}},
		},
		readings: map[string]meteringgrpc.Reading{
			landlordAptB + "/" + meterB1 + "/" + otherMonth: {MeterID: meterB1, Month: otherMonth, Status: "committed"},
		},
	}, boardPayments{status: map[string]string{
		landlordAptB + "/" + otherMonth: "confirmed",
	}}, frozenClock{now: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)})

	rec, body := do(t, api, http.MethodGet, "/v1/landlord/apartments?month="+otherMonth, nil, true)
	require.Equal(t, http.StatusOK, rec.Code)
	rows := body["apartments"].([]any)
	require.Len(t, rows, 1)
	item := rows[0].(map[string]any)
	assert.Equal(t, otherMonth, item["month"])
	assert.Equal(t, true, item["readings_complete"])
	assert.Equal(t, true, item["payment_confirmed"])

	bad, badBody := do(t, api, http.MethodGet, "/v1/landlord/apartments?month=2026-13", nil, true)
	require.Equal(t, http.StatusBadRequest, bad.Code)
	assert.Equal(t, "bad_request", badBody["error"].(map[string]any)["code"])

	empty, emptyBody := do(t, api, http.MethodGet, "/v1/landlord/apartments?month=", nil, true)
	require.Equal(t, http.StatusBadRequest, empty.Code)
	assert.Equal(t, "bad_request", emptyBody["error"].(map[string]any)["code"])

	extra, extraBody := do(t, api, http.MethodGet, "/v1/landlord/apartments?=false", nil, true)
	require.Equal(t, http.StatusBadRequest, extra.Code)
	assert.Equal(t, "bad_request", extraBody["error"].(map[string]any)["code"])
}

func TestLandlordBoardTreatsAwaitingPhotoAsIncomplete(t *testing.T) {
	t.Parallel()
	api := newBoardAPI(t, boardMembership{rows: []membershipgrpc.UserApartment{
		{ApartmentID: landlordAptA, Role: "landlord", Owner: true},
	}}, boardMetering{
		meters: map[string][]meteringgrpc.Meter{
			landlordAptA: {{ID: meterA1, Kind: "electricity"}},
		},
		readings: map[string]meteringgrpc.Reading{
			landlordAptA + "/" + meterA1 + "/" + frozenMonth: {MeterID: meterA1, Month: frozenMonth, Status: "awaiting_upload"},
		},
	}, boardPayments{}, frozenClock{now: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)})

	rec, body := do(t, api, http.MethodGet, "/v1/landlord/apartments", nil, true)
	require.Equal(t, http.StatusOK, rec.Code)
	rows := body["apartments"].([]any)
	require.Len(t, rows, 1)
	assert.Equal(t, false, rows[0].(map[string]any)["readings_complete"])
}
