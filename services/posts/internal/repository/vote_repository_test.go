//go:build integration

package repository_test

import (
	"context"
	"testing"
)

// TestCastVote verifies VOTE-01: one vote per user; direction changeable; no inflation.
func TestCastVote(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
	_ = context.Background()
}

// TestHotScore verifies VOTE-03: hot_score updated in same TX as vote write.
func TestHotScore(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
}

// TestFeedSort verifies VOTE-04 and VOTE-05: New/Top sorts return deterministic order.
func TestFeedSort(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
}
