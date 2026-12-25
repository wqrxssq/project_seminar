// Package clock supplies wall time to billing use cases.
package clock

import (
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
)

var _ app.Clock = System{}

// System reads time.Now.
type System struct{}

func (System) Now() time.Time { return time.Now().UTC() }
