package service_test

import (
	"testing"
)

// ─── Moderation Service test stubs (Phase 7, Wave 0) ─────────────────────────
//
// These tests define the expected behavioral contracts for moderation
// operations. They are in RED state — each calls t.Fatal() because the
// production code (moderation_service.go, extended interfaces) does not
// exist yet. They will turn GREEN as Plans 01–03 deliver the implementation.
//
// NOTE: Mock types (mockCommunityRepository, mockPostRepository) are declared
// in communities_service_test.go and posts_service_test.go respectively.
// Those mocks will be extended with the new interface methods in Task 2.

// TestRemovePost_ModeratorSuccess verifies that a community moderator can
// remove a post. The service should call IsModerator, confirm true, then
// call postRepo.RemovePost with the correct postID and moderator userID.
func TestRemovePost_ModeratorSuccess(t *testing.T) {
	// Setup: mock IsModerator returns true
	// Act: call RemovePost RPC
	// Assert: postRepo.RemovePost was called with correct args
	t.Fatal("not implemented — waiting for moderation_service.go")
}

// TestRemovePost_NonModeratorDenied verifies that a non-moderator user
// cannot remove a post. The service must return codes.PermissionDenied
// without calling postRepo.RemovePost.
func TestRemovePost_NonModeratorDenied(t *testing.T) {
	// Setup: mock IsModerator returns false
	// Act: call RemovePost RPC
	// Assert: returns codes.PermissionDenied
	t.Fatal("not implemented — waiting for moderation_service.go")
}

// TestRemoveComment_ModeratorSuccess verifies that a community moderator
// can remove a comment. The service should call IsModerator, confirm true,
// then call commentRepo.RemoveComment.
func TestRemoveComment_ModeratorSuccess(t *testing.T) {
	t.Fatal("not implemented — waiting for moderation_service.go")
}

// TestBanUser_ModeratorSuccess verifies that a community moderator can ban
// a user. The service should call IsModerator, confirm true, then call
// communityRepo.BanUser with community_id, user_id, banned_by, and reason.
func TestBanUser_ModeratorSuccess(t *testing.T) {
	// Setup: mock IsModerator returns true
	// Act: call BanUser RPC
	// Assert: communityRepo.BanUser called
	t.Fatal("not implemented — waiting for communities_service.go")
}

// TestUnbanUser_ModeratorSuccess verifies that a community moderator can
// unban a previously-banned user. The service must call IsModerator then
// communityRepo.UnbanUser.
func TestUnbanUser_ModeratorSuccess(t *testing.T) {
	t.Fatal("not implemented — waiting for communities_service.go")
}

// TestUpdateCommunity_ModeratorSuccess verifies that a moderator can update
// the community description. The service must call IsModerator, confirm
// true, then call communityRepo.UpdateCommunity.
func TestUpdateCommunity_ModeratorSuccess(t *testing.T) {
	t.Fatal("not implemented — waiting for communities_service.go")
}

// TestStickyPost_ModeratorSuccess verifies that a moderator can sticky a
// post. The service must call IsModerator, confirm true, then call
// postRepo.StickyPost and return the updated post in the response.
func TestStickyPost_ModeratorSuccess(t *testing.T) {
	// Setup: mock IsModerator returns true
	// Act: call StickyPost RPC
	// Assert: postRepo.StickyPost called, response contains updated post
	t.Fatal("not implemented — waiting for moderation_service.go")
}
