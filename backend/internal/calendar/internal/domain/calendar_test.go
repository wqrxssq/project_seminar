package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

func TestLastDayAndDocumentReminder(t *testing.T) {
	t.Parallel()

	feb, err := domain.LastDay("2026-02")
	require.NoError(t, err)
	assert.Equal(t, domain.Date("2026-02-28"), feb)

	dec, err := domain.LastDay("2026-12")
	require.NoError(t, err)
	assert.Equal(t, domain.Date("2026-12-31"), dec)

	remind, err := domain.ReminderDay("2026-11-30")
	require.NoError(t, err)
	assert.Equal(t, domain.Date("2026-11-16"), remind)

	empty, err := domain.ReminderDay("")
	require.NoError(t, err)
	assert.Empty(t, empty)
}

func TestReadingAndPaymentRecipients(t *testing.T) {
	t.Parallel()
	landlord := domain.Member{UserID: "llllllll-llll-4lll-8lll-llllllllllll", Role: domain.RoleLandlord}
	tenant := domain.Member{UserID: "tttttttt-tttt-4ttt-8ttt-tttttttttttt", Role: domain.RoleTenant}
	resident := domain.Member{UserID: "rrrrrrrr-rrrr-4rrr-8rrr-rrrrrrrrrrrr", Role: domain.RoleResident}

	reading := domain.Task{Kind: domain.KindReading}
	assert.Equal(t, []domain.UserID{tenant.UserID}, domain.Recipients(reading, []domain.Member{landlord, tenant}, domain.DocumentFact{}, 1))
	assert.Equal(t, []domain.UserID{resident.UserID}, domain.Recipients(reading, []domain.Member{resident}, domain.DocumentFact{}, 1))
	assert.Empty(t, domain.Recipients(reading, []domain.Member{landlord}, domain.DocumentFact{}, 1))

	payment := domain.Task{Kind: domain.KindPayment}
	assert.ElementsMatch(t, []domain.UserID{tenant.UserID, landlord.UserID}, domain.Recipients(payment, []domain.Member{landlord, tenant}, domain.DocumentFact{}, 1))
	assert.Equal(t, []domain.UserID{tenant.UserID}, domain.Recipients(payment, []domain.Member{tenant}, domain.DocumentFact{}, 1))
}

func TestDocumentVisibilityHidesPrivateAndDeparted(t *testing.T) {
	t.Parallel()
	landlord := domain.Member{UserID: "llllllll-llll-4lll-8lll-llllllllllll", Role: domain.RoleLandlord}
	tenant := domain.Member{UserID: "tttttttt-tttt-4ttt-8ttt-tttttttttttt", Role: domain.RoleTenant}
	task := domain.Task{Kind: domain.KindDocument}
	fact := domain.DocumentFact{
		DocumentID:       "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
		Visibility:       domain.VisibilityOwnSide,
		AuthorRole:       domain.RoleTenant,
		TenantGeneration: 1,
	}
	assert.Equal(t, []domain.UserID{tenant.UserID}, domain.Recipients(task, []domain.Member{landlord, tenant}, fact, 1))
	assert.Empty(t, domain.Recipients(task, []domain.Member{landlord}, fact, 2))

	fact.Visibility = domain.VisibilityBoth
	assert.ElementsMatch(t, []domain.UserID{landlord.UserID, tenant.UserID}, domain.Recipients(task, []domain.Member{landlord, tenant}, fact, 1))
	assert.Equal(t, []domain.UserID{landlord.UserID}, domain.Recipients(task, []domain.Member{landlord, tenant}, fact, 2))
}
