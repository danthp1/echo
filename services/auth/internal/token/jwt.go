package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AuthClaims holds the custom JWT claims for the auth service.
// It embeds jwt.RegisteredClaims for standard fields (exp, iat, iss).
type AuthClaims struct {
	UserID   string `json:"user_id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// SignAccessToken creates a signed HS256 JWT access token that expires in 15 minutes.
// The token contains the user's ID, email, and username as custom claims.
func SignAccessToken(secret []byte, userID, email, username string) (string, error) {
	return SignAccessTokenWithExpiry(secret, userID, email, username, 15*time.Minute)
}

// SignAccessTokenWithExpiry creates a signed HS256 JWT access token with a custom
// expiry duration relative to now. Negative durations produce expired tokens (used in tests).
func SignAccessTokenWithExpiry(secret []byte, userID, email, username string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := AuthClaims{
		UserID:   userID,
		Email:    email,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "reddit-clone-auth",
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString(secret)
}

// ParseAccessToken validates a JWT access token string and returns the embedded claims.
// It enforces HS256 signing (rejects alg=none and non-HMAC algorithms) and verifies
// the token's expiry, issuer, and signature.
func ParseAccessToken(secret []byte, tokenStr string) (*AuthClaims, error) {
	tok, err := jwt.ParseWithClaims(tokenStr, &AuthClaims{}, func(token *jwt.Token) (any, error) {
		// Strictly require HMAC signing — reject alg=none and RS256 attacks.
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := tok.Claims.(*AuthClaims)
	if !ok {
		return nil, fmt.Errorf("invalid claims type")
	}
	return claims, nil
}
