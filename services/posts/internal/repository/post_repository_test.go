//go:build integration

package repository_test

import (
	"context"
	"testing"
)

// TestCreatePost verifies POST-01 and POST-02.
func TestCreatePost(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
	_ = context.Background()
}

// TestGetPost verifies POST-04: post detail including [deleted] behavior.
func TestGetPost(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
}

// TestEditDeletePost verifies POST-05 and POST-06.
func TestEditDeletePost(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
}

// TestPagination verifies POST-07: cursor-based pagination does not repeat or skip posts.
func TestPagination(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
}
