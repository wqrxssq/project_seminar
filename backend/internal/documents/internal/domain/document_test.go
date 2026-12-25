package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

func TestOwnSideHidesFromTheOtherSide(t *testing.T) {
	t.Parallel()
	doc := domain.Document{
		Visibility: domain.VisibilityOwnSide, AuthorRole: domain.RoleTenant,
		TenantGeneration: 1, Status: domain.StatusAvailable,
	}
	assert.True(t, domain.Visible(doc, domain.RoleTenant, 1))
	assert.False(t, domain.Visible(doc, domain.RoleLandlord, 1))
}

func TestDepartedBothSidesStaysWithLandlordAndHidesFromNextTenant(t *testing.T) {
	t.Parallel()
	doc := domain.Document{
		Visibility: domain.VisibilityBoth, AuthorRole: domain.RoleTenant,
		TenantGeneration: 1, Status: domain.StatusAvailable,
	}
	assert.True(t, domain.Visible(doc, domain.RoleLandlord, 2))
	assert.False(t, domain.Visible(doc, domain.RoleTenant, 2))
}

func TestDepartedOwnSideIsVisibleToNobody(t *testing.T) {
	t.Parallel()
	doc := domain.Document{
		Visibility: domain.VisibilityOwnSide, AuthorRole: domain.RoleTenant,
		TenantGeneration: 1, Status: domain.StatusAvailable,
	}
	assert.False(t, domain.Visible(doc, domain.RoleLandlord, 2))
	assert.False(t, domain.Visible(doc, domain.RoleTenant, 2))
}

func TestTenantCannotDeleteLandlordDocument(t *testing.T) {
	t.Parallel()
	doc := domain.Document{AuthorUserID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", AuthorRole: domain.RoleLandlord}
	assert.False(t, domain.CanDelete(doc, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", domain.RoleTenant))
	assert.True(t, domain.CanDelete(doc, "cccccccc-cccc-4ccc-8ccc-cccccccccccc", domain.RoleLandlord))
}

func TestPDFUpToTwentyMegabytes(t *testing.T) {
	t.Parallel()
	_, err := domain.ParseFileIntent("application/pdf", 4)
	require.NoError(t, err)
	_, err = domain.ParseFileIntent("application/pdf", domain.MaxFileBytes+1)
	require.ErrorIs(t, err, domain.ErrFileTooLarge)
}
