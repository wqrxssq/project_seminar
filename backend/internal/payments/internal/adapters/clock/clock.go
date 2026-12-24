// Package clock supplies confirmation time.
package clock

import (
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/app"
)

var _ app.Clock = Clock{}

// Clock reads UTC now.
type Clock struct{}

func New() Clock { return Clock{} }

func (Clock) Now() time.Time { return time.Now().UTC() }
