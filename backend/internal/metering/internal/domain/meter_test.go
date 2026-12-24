package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

func TestNewMeterAcceptsReadyKindsAndCustomName(t *testing.T) {
	t.Parallel()
	id := domain.MeterID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	apt := domain.ApartmentID("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")

	elec, err := domain.NewMeter(id, apt, domain.KindElectricity, "")
	require.NoError(t, err)
	assert.Equal(t, domain.KindElectricity, elec.Kind)

	heat, err := domain.NewMeter(id, apt, domain.KindCustom, "  отопление  ")
	require.NoError(t, err)
	assert.Equal(t, "отопление", heat.Name)

	_, err = domain.NewMeter(id, apt, domain.KindCustom, " ")
	require.ErrorIs(t, err, domain.ErrInvalidName)

	_, err = domain.ParseKind("water")
	require.ErrorIs(t, err, domain.ErrInvalidKind)
}

func TestParsePhotoIntentRejectsPDFAndOversize(t *testing.T) {
	t.Parallel()
	_, err := domain.ParsePhotoIntent("application/pdf", 100)
	require.ErrorIs(t, err, domain.ErrPhotoType)

	_, err = domain.ParsePhotoIntent("image/jpeg", 20<<20+1)
	require.ErrorIs(t, err, domain.ErrPhotoTooLarge)

	got, err := domain.ParsePhotoIntent("image/png", 12)
	require.NoError(t, err)
	assert.Equal(t, "image/png", got.ContentType)
}

func TestCanSubmitFollowsTenantThenResidentThenLandlord(t *testing.T) {
	t.Parallel()
	tenant := domain.Member{Role: domain.RoleTenant}
	landlord := domain.Member{Role: domain.RoleLandlord}
	resident := domain.Member{Role: domain.RoleResident}

	assert.True(t, domain.CanSubmit(domain.RoleTenant, []domain.Member{landlord, tenant}))
	assert.False(t, domain.CanSubmit(domain.RoleLandlord, []domain.Member{landlord, tenant}))
	assert.True(t, domain.CanSubmit(domain.RoleResident, []domain.Member{resident}))
	assert.False(t, domain.CanSubmit(domain.RoleLandlord, []domain.Member{resident}))
	assert.True(t, domain.CanSubmit(domain.RoleLandlord, []domain.Member{landlord}))
}
