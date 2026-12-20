// Package app holds identity use cases and the ports they need.
package app

import "github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"

// TokenIssuer signs an access JWT. adapters/tokensigner implements it.
type TokenIssuer interface {
	Issue(userID domain.UserID) (token string, expiresIn int, err error)
}
