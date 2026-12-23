// Package codes issues unguessable invite codes from crypto/rand.
package codes

import (
	"crypto/rand"
	"encoding/base64"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
)

const codeBytes = 32

var _ app.InviteCodes = Generator{}

// Generator returns a 256-bit URL-safe invite code.
type Generator struct{}

func New() Generator { return Generator{} }

func (Generator) NewCode() (string, error) {
	var buf [codeBytes]byte
	// Go 1.24+ crypto/rand.Read always fills the buffer.
	_, _ = rand.Read(buf[:])
	return base64.RawURLEncoding.EncodeToString(buf[:]), nil
}
