package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

const (
	apartmentA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	apartmentB = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userTenant = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	userLord   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	userOut    = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	meterOne   = "ffffffff-ffff-4fff-8fff-ffffffffffff"
	meterTwo   = "11111111-1111-4111-8111-111111111111"
	documentA  = "22222222-2222-4222-8222-222222222222"
)

func twoSides() stubMembership {
	return stubMembership{
		roles: map[string]domain.Role{
			apartmentA + "/" + userTenant: domain.RoleTenant,
			apartmentA + "/" + userLord:   domain.RoleLandlord,
		},
		members: []domain.Member{
			{UserID: userLord, Role: domain.RoleLandlord},
			{UserID: userTenant, Role: domain.RoleTenant},
		},
		generation: 1,
	}
}

func TestMeterRegisteredOpensReadingAndPaymentTasks(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	inbox := app.NewInbox(store, &seqIDs{}, frozenClock{today: "2026-12-24"}, passthroughTx{})
	require.NoError(t, inbox.MeterRegistered(t.Context(), apartmentA, meterOne))
	require.NoError(t, inbox.MeterRegistered(t.Context(), apartmentA, meterTwo))

	listed, err := app.NewListTasks(store, twoSides(), stubApartments{}, &seqIDs{n: 10}, frozenClock{today: "2026-12-24"}, passthroughTx{}).
		Handle(t.Context(), userTenant, apartmentA, "")
	require.NoError(t, err)
	assert.Equal(t, 3, countOpen(listed, domain.KindReading)+countOpen(listed, domain.KindPayment))
	assert.Equal(t, 2, countOpen(listed, domain.KindReading))
	assert.Equal(t, 1, countOpen(listed, domain.KindPayment))
}

func TestReadingCommittedClosesOnlyThatMeter(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	inbox := app.NewInbox(store, &seqIDs{}, frozenClock{today: "2026-12-24"}, passthroughTx{})
	require.NoError(t, inbox.MeterRegistered(t.Context(), apartmentA, meterOne))
	require.NoError(t, inbox.MeterRegistered(t.Context(), apartmentA, meterTwo))
	require.NoError(t, inbox.ReadingCommitted(t.Context(), apartmentA, meterOne, "2026-12"))

	listed, err := app.NewListTasks(store, twoSides(), stubApartments{}, &seqIDs{n: 10}, frozenClock{today: "2026-12-24"}, passthroughTx{}).
		Handle(t.Context(), userLord, apartmentA, "2026-12")
	require.NoError(t, err)
	assert.Equal(t, 1, countOpen(listed, domain.KindReading))
	assert.Equal(t, 1, countClosed(listed, domain.KindReading))
}

func TestPaymentTaskOpensUntilSettledForOneSide(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := stubMembership{
		roles:      map[string]domain.Role{apartmentA + "/" + userTenant: domain.RoleTenant},
		members:    []domain.Member{{UserID: userTenant, Role: domain.RoleTenant}},
		generation: 1,
	}
	listed, err := app.NewListTasks(store, members, stubApartments{}, &seqIDs{}, frozenClock{today: "2026-12-24"}, passthroughTx{}).
		Handle(t.Context(), userTenant, apartmentA, "")
	require.NoError(t, err)
	assert.Equal(t, 1, countOpen(listed, domain.KindPayment))

	inbox := app.NewInbox(store, &seqIDs{n: 5}, frozenClock{today: "2026-12-24"}, passthroughTx{})
	require.NoError(t, inbox.PaymentSettled(t.Context(), apartmentA, "2026-12"))
	listed, err = app.NewListTasks(store, members, stubApartments{}, &seqIDs{n: 8}, frozenClock{today: "2026-12-24"}, passthroughTx{}).
		Handle(t.Context(), userTenant, apartmentA, "")
	require.NoError(t, err)
	assert.Equal(t, 0, countOpen(listed, domain.KindPayment))
}

func TestMaintenanceVisibleAndAuthErrors(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	create := app.NewCreateMaintenanceTask(store, twoSides(), stubApartments{missing: map[domain.ApartmentID]struct{}{apartmentB: {}}}, &seqIDs{}, passthroughTx{})
	got, err := create.Handle(t.Context(), userTenant, apartmentA, "boiler", "2026-12-20")
	require.NoError(t, err)
	assert.Equal(t, "boiler", got.Title)

	listed, err := app.NewListTasks(store, twoSides(), stubApartments{}, &seqIDs{n: 4}, frozenClock{today: "2026-12-24"}, passthroughTx{}).
		Handle(t.Context(), userLord, apartmentA, "2026-12")
	require.NoError(t, err)
	require.GreaterOrEqual(t, countOpen(listed, domain.KindMaintenance), 1)

	_, err = app.NewListTasks(store, twoSides(), stubApartments{}, &seqIDs{}, frozenClock{today: "2026-12-24"}, passthroughTx{}).
		Handle(t.Context(), userOut, apartmentA, "")
	require.ErrorIs(t, err, domain.ErrNotMember)

	_, err = app.NewListTasks(store, twoSides(), stubApartments{missing: map[domain.ApartmentID]struct{}{apartmentB: {}}}, &seqIDs{}, frozenClock{today: "2026-12-24"}, passthroughTx{}).
		Handle(t.Context(), userOut, apartmentB, "")
	require.ErrorIs(t, err, domain.ErrApartmentNotFound)
}

func TestCompleteMaintenanceClosesAndEmitsFact(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	create := app.NewCreateMaintenanceTask(store, twoSides(), stubApartments{}, &seqIDs{}, passthroughTx{})
	got, err := create.Handle(t.Context(), userTenant, apartmentA, "boiler", "2026-12-20")
	require.NoError(t, err)

	events := &memEvents{}
	closed, err := app.NewCompleteMaintenanceTask(store, twoSides(), stubApartments{}, events, passthroughTx{}).
		Handle(t.Context(), userLord, apartmentA, string(got.ID))
	require.NoError(t, err)
	assert.Equal(t, domain.StatusClosed, closed.Status)
	require.Len(t, events.completed, 1)
	assert.Equal(t, "boiler", events.completed[0].Title)

	_, err = app.NewCompleteMaintenanceTask(store, twoSides(), stubApartments{}, events, passthroughTx{}).
		Handle(t.Context(), userTenant, apartmentA, string(got.ID))
	require.ErrorIs(t, err, domain.ErrTaskClosed)
	assert.Len(t, events.completed, 1)
}

func TestDocumentDatedReminderAndNoDate(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	inbox := app.NewInbox(store, &seqIDs{}, frozenClock{today: "2026-11-01"}, passthroughTx{})
	require.NoError(t, inbox.ApplyDocumentDated(t.Context(), app.DocumentDated{
		DocumentID: documentA, ApartmentID: apartmentA, ExpiresOn: "2026-11-30",
		Visibility: domain.VisibilityBoth, AuthorUserID: userLord, AuthorRole: "landlord", TenantGeneration: 1,
	}))
	task, err := store.GetDocumentTask(t.Context(), documentA)
	require.NoError(t, err)
	assert.Equal(t, domain.Date("2026-11-16"), task.DueOn)
	assert.Equal(t, domain.StatusOpen, task.Status)

	require.NoError(t, inbox.ApplyDocumentDated(t.Context(), app.DocumentDated{
		DocumentID: "33333333-3333-4333-8333-333333333333", ApartmentID: apartmentA,
		Visibility: domain.VisibilityBoth, AuthorUserID: userLord, AuthorRole: "landlord", TenantGeneration: 1,
	}))
	_, err = store.GetDocumentTask(t.Context(), "33333333-3333-4333-8333-333333333333")
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestDocumentDatedMovesDueAndReopensReminder(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	inbox := app.NewInbox(store, &seqIDs{}, frozenClock{today: "2026-11-01"}, passthroughTx{})
	apply := func(expires string, deleted bool) {
		t.Helper()
		require.NoError(t, inbox.ApplyDocumentDated(t.Context(), app.DocumentDated{
			DocumentID: documentA, ApartmentID: apartmentA, ExpiresOn: expires,
			Visibility: domain.VisibilityBoth, AuthorUserID: userLord, AuthorRole: "landlord",
			TenantGeneration: 1, Deleted: deleted,
		}))
	}

	apply("2026-11-30", false)
	task, err := store.GetDocumentTask(t.Context(), documentA)
	require.NoError(t, err)
	assert.Equal(t, domain.Date("2026-11-16"), task.DueOn)
	assert.Equal(t, domain.Month("2026-11"), task.Month)
	assert.Equal(t, domain.StatusOpen, task.Status)
	firstID := task.ID

	apply("2026-12-20", false)
	task, err = store.GetDocumentTask(t.Context(), documentA)
	require.NoError(t, err)
	assert.Equal(t, firstID, task.ID)
	assert.Equal(t, domain.Date("2026-12-06"), task.DueOn)
	assert.Equal(t, domain.Month("2026-12"), task.Month)
	assert.Equal(t, domain.StatusOpen, task.Status)

	apply("", false)
	task, err = store.GetDocumentTask(t.Context(), documentA)
	require.NoError(t, err)
	assert.Equal(t, firstID, task.ID)
	assert.Equal(t, domain.StatusClosed, task.Status)

	apply("2026-12-20", false)
	task, err = store.GetDocumentTask(t.Context(), documentA)
	require.NoError(t, err)
	assert.Equal(t, firstID, task.ID)
	assert.Equal(t, domain.StatusOpen, task.Status)
	assert.Equal(t, domain.Date("2026-12-06"), task.DueOn)
	assert.Equal(t, domain.Month("2026-12"), task.Month)

	apply("2026-12-20", true)
	task, err = store.GetDocumentTask(t.Context(), documentA)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusClosed, task.Status)

	apply("2027-01-15", false)
	task, err = store.GetDocumentTask(t.Context(), documentA)
	require.NoError(t, err)
	assert.Equal(t, firstID, task.ID)
	assert.Equal(t, domain.StatusOpen, task.Status)
	assert.Equal(t, domain.Date("2027-01-01"), task.DueOn)
	assert.Equal(t, domain.Month("2027-01"), task.Month)
}

func TestSweepOpensPaymentTaskWithoutListOrMeter(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	catalog := stubCatalog{ids: []domain.ApartmentID{apartmentA}}
	require.NoError(t, app.NewSweep(store, catalog, &seqIDs{}, frozenClock{today: "2026-12-31"}, passthroughTx{}).Handle(t.Context()))

	task, err := store.GetPaymentTask(t.Context(), apartmentA, "2026-12")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusOpen, task.Status)
	assert.Equal(t, domain.Date("2026-12-31"), task.DueOn)

	events := &memEvents{}
	require.NoError(t, app.NewRequestDue(store, twoSides(), events, frozenClock{today: "2026-12-31"}, passthroughTx{}).Handle(t.Context()))
	require.NotEmpty(t, events.dues)
	found := false
	for _, due := range events.dues {
		if due.Kind == domain.KindPayment {
			found = true
			assert.NotEmpty(t, due.RecipientIDs)
		}
	}
	assert.True(t, found)
}

func TestDueAsksMembersNowAndClosedSideIsEmpty(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	inbox := app.NewInbox(store, &seqIDs{}, frozenClock{today: "2026-12-24"}, passthroughTx{})
	require.NoError(t, inbox.MeterRegistered(t.Context(), apartmentA, meterOne))
	events := &memEvents{}
	members := twoSides()
	require.NoError(t, app.NewRequestDue(store, members, events, frozenClock{today: "2026-12-31"}, passthroughTx{}).Handle(t.Context()))
	require.NotEmpty(t, events.dues)

	members.members = []domain.Member{{UserID: userLord, Role: domain.RoleLandlord}}
	events.dues = nil
	require.NoError(t, app.NewRequestDue(store, members, events, frozenClock{today: "2026-12-31"}, passthroughTx{}).Handle(t.Context()))
	for _, due := range events.dues {
		if due.Kind == domain.KindReading {
			assert.Empty(t, due.RecipientIDs)
		}
	}
}

func countOpen(tasks []domain.Task, kind domain.Kind) int {
	n := 0
	for i := range tasks {
		if tasks[i].Kind == kind && tasks[i].Status == domain.StatusOpen {
			n++
		}
	}
	return n
}

func countClosed(tasks []domain.Task, kind domain.Kind) int {
	n := 0
	for i := range tasks {
		if tasks[i].Kind == kind && tasks[i].Status == domain.StatusClosed {
			n++
		}
	}
	return n
}
