package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

const (
	apartmentA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userTenant = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userLord   = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	userNext   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	documentID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	objectID   = "ffffffff-ffff-4fff-8fff-ffffffffffff"
)

func members(generation int, tenant string) stubMembership {
	access := map[string]app.Access{
		apartmentA + "/" + userLord: {Role: domain.RoleLandlord, Generation: generation},
	}
	if tenant != "" {
		access[apartmentA+"/"+tenant] = app.Access{Role: domain.RoleTenant, Generation: generation}
	}
	return stubMembership{access: access}
}

func TestOwnSideHiddenFromOtherSideIncludingDownload(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	who := members(1, userTenant)
	_, err := app.NewCreateDocument(store, who, stubMedia{id: objectID}, stubIDs{id: documentID}, passthroughTx{}).
		Handle(t.Context(), userTenant, apartmentA, "паспорт", "contract", "own_side", "", "application/pdf", 4)
	require.NoError(t, err)
	events := &memEvents{}
	require.NoError(t, app.NewCommitFile(store, passthroughTx{}, events).HandleCommitted(t.Context(), objectID))
	require.Len(t, events.dated, 1)

	listed, err := app.NewListDocuments(store, who).Handle(t.Context(), userLord, apartmentA)
	require.NoError(t, err)
	assert.Empty(t, listed)

	err = app.NewAuthorizeDownload(store, who).Handle(t.Context(), userLord, objectID)
	require.ErrorIs(t, err, domain.ErrNotMember)

	listed, err = app.NewListDocuments(store, who).Handle(t.Context(), userTenant, apartmentA)
	require.NoError(t, err)
	require.Len(t, listed, 1)
}

func TestLandlordDeletesTenantFileAndNextTenantMissesOldBothSides(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	who := members(1, userTenant)
	_, err := app.NewCreateDocument(store, who, stubMedia{id: objectID}, stubIDs{id: documentID}, passthroughTx{}).
		Handle(t.Context(), userTenant, apartmentA, "гарантия", "warranty", "both_sides", "2026-11-30", "application/pdf", 4)
	require.NoError(t, err)
	require.NoError(t, app.NewCommitFile(store, passthroughTx{}, &memEvents{}).HandleCommitted(t.Context(), objectID))

	err = app.NewDeleteDocument(store, who, passthroughTx{}, &memEvents{}).
		Handle(t.Context(), userTenant, apartmentA, documentID)
	require.NoError(t, err)

	store = newMemStore()
	_, err = app.NewCreateDocument(store, who, stubMedia{id: objectID}, stubIDs{id: documentID}, passthroughTx{}).
		Handle(t.Context(), userTenant, apartmentA, "гарантия", "warranty", "both_sides", "", "application/pdf", 4)
	require.NoError(t, err)
	require.NoError(t, app.NewCommitFile(store, passthroughTx{}, &memEvents{}).HandleCommitted(t.Context(), objectID))

	after := members(2, userNext)
	listed, err := app.NewListDocuments(store, after).Handle(t.Context(), userLord, apartmentA)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	listed, err = app.NewListDocuments(store, after).Handle(t.Context(), userNext, apartmentA)
	require.NoError(t, err)
	assert.Empty(t, listed)
}
