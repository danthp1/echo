package service_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/dthoesen/reddit-clone/services/posts/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEncodeDecode verifies that EncodeCursor + DecodeCursor round-trips correctly.
func TestEncodeDecode(t *testing.T) {
	const value = "123.45"
	const id = "550e8400-e29b-41d4-a716-446655440000"

	cursor := service.EncodeCursor(value, id)
	assert.NotEmpty(t, cursor, "cursor should not be empty")

	decodedValue, decodedID, err := service.DecodeCursor(cursor)
	require.NoError(t, err)
	assert.Equal(t, value, decodedValue)
	assert.Equal(t, id, decodedID)
}

// TestDecodeEmptyCursor verifies that an empty cursor returns empty strings without error.
func TestDecodeEmptyCursor(t *testing.T) {
	value, id, err := service.DecodeCursor("")
	require.NoError(t, err)
	assert.Equal(t, "", value)
	assert.Equal(t, "", id)
}

// TestDecodeInvalidCursor verifies that a non-base64 string returns an error.
func TestDecodeInvalidCursor(t *testing.T) {
	_, _, err := service.DecodeCursor("not-valid-base64!!!")
	require.Error(t, err)
}

// TestEncodeHotCursor verifies that EncodeHotCursor encodes a float and the decoded
// value parses back to approximately the original float.
func TestEncodeHotCursor(t *testing.T) {
	const hotScore = 12.345
	const id = "550e8400-e29b-41d4-a716-446655440001"

	cursor := service.EncodeHotCursor(hotScore, id)
	assert.NotEmpty(t, cursor)

	value, decodedID, err := service.DecodeCursor(cursor)
	require.NoError(t, err)
	assert.Equal(t, id, decodedID)

	parsed, err := strconv.ParseFloat(value, 64)
	require.NoError(t, err)
	assert.InDelta(t, hotScore, parsed, 0.001, "decoded hot_score should be approximately equal to original")
}

// TestEncodeNewCursor verifies that EncodeNewCursor encodes a time.Time as nanoseconds
// and the decoded value parses back to a nanosecond timestamp.
func TestEncodeNewCursor(t *testing.T) {
	ts := time.Now().UTC().Truncate(time.Nanosecond)
	const id = "550e8400-e29b-41d4-a716-446655440002"

	cursor := service.EncodeNewCursor(ts, id)
	assert.NotEmpty(t, cursor)

	value, decodedID, err := service.DecodeCursor(cursor)
	require.NoError(t, err)
	assert.Equal(t, id, decodedID)

	nanos, err := strconv.ParseInt(value, 10, 64)
	require.NoError(t, err)
	// Reconstruct time and compare — should be exact to nanosecond
	reconstructed := time.Unix(0, nanos).UTC()
	assert.Equal(t, ts.UnixNano(), reconstructed.UnixNano(),
		"decoded nanoseconds should match original timestamp")
}
