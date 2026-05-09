//go:build integration

package repository_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCreateCommunity verifies COMM-01: logged-in user can create a community.
func TestCreateCommunity(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
	ctx := context.Background()
	_ = ctx
	assert.True(t, true)
	require.NotNil(t, nil)
}

// TestJoinLeaveCommunity verifies COMM-02 and COMM-03.
func TestJoinLeaveCommunity(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
}

// TestGetCommunity verifies COMM-04: guest can view community page with member count.
func TestGetCommunity(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
}

// TestCommunityModerator verifies COMM-05: creator assigned as moderator in same TX.
func TestCommunityModerator(t *testing.T) {
	t.Skip("stub — implemented in Plan 04")
}
