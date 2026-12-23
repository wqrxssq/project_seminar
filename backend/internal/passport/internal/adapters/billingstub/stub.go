// Package billingstub is the R3.1 stand-in for billing apartment limits.
// Real base/Premium caps belong to R4; this adapter always allows another apartment.
package billingstub

import (
	"context"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// AlwaysAllowLimit is high enough that ClaimOwner's slot check does not fire
// until R4 replaces this stub with a real entitlement.
const AlwaysAllowLimit = 1_000_000

var _ app.Entitlements = Stub{}

// Stub always reports AlwaysAllowLimit.
type Stub struct{}

func New() Stub { return Stub{} }

func (Stub) ApartmentLimit(context.Context, domain.UserID) (int, error) {
	return AlwaysAllowLimit, nil
}
