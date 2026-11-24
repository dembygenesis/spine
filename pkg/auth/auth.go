// Package auth issues and checks tokens.
package auth

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrInvalidToken is any token that does not prove who the caller is.
var ErrInvalidToken = errors.New("invalid token")

// minSecretLen is the shortest HS256 key accepted. A short key is guessable,
// and a service that signs with one should not start.
const minSecretLen = 32

// accessTTL is short on purpose: the token proves identity only. What the caller
// may do is read from storage on every request, so it needs no long life.
const accessTTL = 15 * time.Minute

// JWTService signs and verifies access tokens.
type JWTService struct {
	secret []byte
}

// NewJWTService refuses a missing or short secret.
func NewJWTService(secret string) (*JWTService, error) {
	if len(secret) < minSecretLen {
		return nil, fmt.Errorf("auth: secret must be at least %d bytes", minSecretLen)
	}
	return &JWTService{secret: []byte(secret)}, nil
}

// Issue signs a token naming userID.
func (s *JWTService) Issue(userID string) (string, error) {
	now := time.Now()
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(accessTTL)),
	})
	return t.SignedString(s.secret)
}

// Authenticate turns an Authorization header value into a user id.
func (s *JWTService) Authenticate(bearer string) (string, error) {
	raw, ok := strings.CutPrefix(bearer, "Bearer ")
	if !ok || raw == "" {
		return "", ErrInvalidToken
	}
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || claims.Subject == "" {
		return "", ErrInvalidToken
	}
	return claims.Subject, nil
}
