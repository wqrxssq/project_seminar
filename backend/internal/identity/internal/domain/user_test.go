package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

func TestParseUserID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		raw     string
		wantErr bool
	}{
		{"11111111-1111-4111-8111-111111111111", false},
		{"AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA", false},
		{"", true},
		{"not-a-uuid", true},
		{"11111111111141118111111111111111", true},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			t.Parallel()
			got, err := domain.ParseUserID(tt.raw)
			if tt.wantErr {
				require.ErrorIs(t, err, domain.ErrInvalidUserID)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, domain.UserID(tt.raw), got)
		})
	}
}
