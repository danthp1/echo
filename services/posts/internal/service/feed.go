package service

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// EncodeCursor creates an opaque base64 cursor from the sort value and ID.
// For HOT: value is hot_score as float string.
// For NEW: value is created_at as a RFC3339Nano string.
// For TOP: value is score as an integer string.
func EncodeCursor(value string, id string) string {
	raw := fmt.Sprintf("%s:%s", value, id)
	return base64.StdEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor extracts the value string and ID from an opaque cursor.
// Returns empty strings for an empty cursor (first page).
func DecodeCursor(cursor string) (value string, id string, err error) {
	if cursor == "" {
		return "", "", nil
	}
	b, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return "", "", fmt.Errorf("invalid cursor encoding: %w", err)
	}
	parts := strings.SplitN(string(b), ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid cursor format")
	}
	return parts[0], parts[1], nil
}

// EncodeHotCursor encodes hot_score + post ID into an opaque cursor for HOT feed pagination.
func EncodeHotCursor(hotScore float64, id string) string {
	return EncodeCursor(strconv.FormatFloat(hotScore, 'f', 7, 64), id)
}

// EncodeNewCursor encodes created_at + post ID into an opaque cursor for NEW feed pagination.
func EncodeNewCursor(createdAt time.Time, id string) string {
	return EncodeCursor(strconv.FormatInt(createdAt.UnixNano(), 10), id)
}

// EncodeTopCursor encodes score + post ID into an opaque cursor for TOP feed pagination.
func EncodeTopCursor(score int, id string) string {
	return EncodeCursor(strconv.Itoa(score), id)
}
