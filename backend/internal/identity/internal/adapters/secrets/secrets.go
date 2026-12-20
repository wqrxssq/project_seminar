// Package secrets hashes OTPs and draws login secrets.
package secrets

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

var (
	_ app.CodeHasher       = (*Hasher)(nil)
	_ app.CodeGenerator    = (*Generator)(nil)
	_ app.RefreshGenerator = (*Generator)(nil)
)

// Hasher HMACs a sign-in code with a server pepper (ADR 0011).
type Hasher struct {
	pepper []byte
}

func NewHasher(pepper string) *Hasher {
	return &Hasher{pepper: []byte(pepper)}
}

func (h *Hasher) Hash(phone domain.Phone, code string) string {
	mac := hmac.New(sha256.New, h.pepper)
	_, _ = mac.Write([]byte(string(phone) + ":" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

func (h *Hasher) Equal(phone domain.Phone, code, hash string) bool {
	want, err := hex.DecodeString(hash)
	if err != nil {
		return false
	}
	got, err := hex.DecodeString(h.Hash(phone, code))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

// Generator draws OTPs and refresh tokens from crypto/rand.
type Generator struct{}

func NewGenerator() *Generator { return &Generator{} }

func (g *Generator) SignInCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("draw sign-in code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (g *Generator) RefreshToken() (string, string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", "", fmt.Errorf("draw refresh token: %w", err)
	}
	plain := base64.RawURLEncoding.EncodeToString(buf[:])
	return plain, g.HashRefresh(plain), nil
}

func (g *Generator) HashRefresh(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}
