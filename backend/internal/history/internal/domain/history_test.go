package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
)

func TestFeedTextsStayStable(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "Замена техники: Холодильник", domain.ApplianceText("Холодильник"))
	assert.Equal(t, "Обслуживание: boiler", domain.MaintenanceText("boiler"))
	assert.Equal(t, "Платёж 2026-12 подтверждён", domain.PaymentText("2026-12"))
}
