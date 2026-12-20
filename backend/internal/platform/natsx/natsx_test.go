package natsx_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
)

func TestSubjectPrefixesEventType(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "events.content.deck.ready", natsx.Subject("content.deck.ready"))
}
