package token_test

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/dthoesen/reddit-clone/services/auth/internal/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testSecret = []byte("test-secret-key-for-unit-tests-only")

// TestSignAccessToken_Success verifies that signing produces a non-empty token string.
func TestSignAccessToken_Success(t *testing.T) {
	tok, err := token.SignAccessToken(testSecret, "user-123", "test@example.com", "testuser")
	require.NoError(t, err)
	assert.NotEmpty(t, tok, "signed token should not be empty")
}

// TestParseAccessToken_ValidToken verifies that a freshly signed token can be parsed
// and that the returned claims match the input values.
func TestParseAccessToken_ValidToken(t *testing.T) {
	tok, err := token.SignAccessToken(testSecret, "user-123", "test@example.com", "testuser")
	require.NoError(t, err)

	claims, err := token.ParseAccessToken(testSecret, tok)
	require.NoError(t, err)
	require.NotNil(t, claims)

	assert.Equal(t, "user-123", claims.UserID)
	assert.Equal(t, "test@example.com", claims.Email)
	assert.Equal(t, "testuser", claims.Username)
}

// TestParseAccessToken_ExpiredToken verifies that a token with ExpiresAt in the past
// is rejected with an error containing "token is expired".
func TestParseAccessToken_ExpiredToken(t *testing.T) {
	// Use SignAccessToken to get a valid token shape, then manually craft one
	// with an expiry in the past by calling the package's internal test helper.
	// Since we cannot set expiry externally, we use the package-level test export.
	tok, err := token.SignAccessTokenWithExpiry(testSecret, "user-123", "test@example.com", "testuser", -1*time.Minute)
	require.NoError(t, err)

	_, err = token.ParseAccessToken(testSecret, tok)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "token is expired")
}

// TestParseAccessToken_AlgNone verifies that a token crafted with alg=none in its
// header is rejected with an "unexpected signing method" error.
func TestParseAccessToken_AlgNone(t *testing.T) {
	// Craft a fake JWT with alg=none by base64-encoding the header manually.
	// Format: base64url(header) + "." + base64url(payload) + "." + ""
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"user_id":"attacker","email":"bad@example.com","username":"bad","exp":9999999999}`))
	algNoneToken := strings.Join([]string{header, payload, ""}, ".")

	_, err := token.ParseAccessToken(testSecret, algNoneToken)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected signing method")
}

// TestParseAccessToken_WrongSecret verifies that a token signed with secret A
// cannot be parsed with secret B.
func TestParseAccessToken_WrongSecret(t *testing.T) {
	secretA := []byte("secret-a-for-signing")
	secretB := []byte("secret-b-for-parsing")

	tok, err := token.SignAccessToken(secretA, "user-123", "test@example.com", "testuser")
	require.NoError(t, err)

	_, err = token.ParseAccessToken(secretB, tok)
	require.Error(t, err, "parsing with wrong secret should fail")
}
