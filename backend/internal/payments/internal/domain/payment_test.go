package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

func TestReceiptDoesNotCloseAndConfirmDoes(t *testing.T) {
	t.Parallel()
	open := domain.Open("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "2026-12")
	attached := open.AttachReceipt("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	assert.Equal(t, domain.StatusReceiptAttached, attached.Status)

	closed := attached.Confirm(time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, domain.StatusConfirmed, closed.Status)
	assert.Equal(t, domain.ObjectID("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"), closed.ReceiptObjectID)
}

func TestPDFReceiptIsAcceptedAndPhotoCapHolds(t *testing.T) {
	t.Parallel()
	got, err := domain.ParseFileIntent("application/pdf", 4)
	require.NoError(t, err)
	assert.Equal(t, "application/pdf", got.ContentType)

	_, err = domain.ParseFileIntent("application/zip", 4)
	require.ErrorIs(t, err, domain.ErrFileType)
	_, err = domain.ParseFileIntent("application/pdf", domain.MaxFileBytes+1)
	require.ErrorIs(t, err, domain.ErrFileTooLarge)
}

func TestTwoSidesNeedsLandlordAndTenant(t *testing.T) {
	t.Parallel()
	assert.False(t, domain.TwoSides([]domain.Member{{Role: domain.RoleTenant}}))
	assert.True(t, domain.TwoSides([]domain.Member{
		{Role: domain.RoleLandlord},
		{Role: domain.RoleTenant},
	}))
}
