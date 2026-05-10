// Package service provides gRPC service implementations for the messaging service.
package service

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// extractUserID reads X-User-ID from incoming gRPC metadata.
// grpc-gateway forwards this header via WithIncomingHeaderMatcher in main.go.
// T-06-01: In Phase 6 this header is trusted as-is; Phase 8 adds Traefik JWT middleware
// that will set this header after validating the JWT, preventing spoofing.
func extractUserID(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "missing metadata")
	}
	values := md.Get("x-user-id")
	if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
		return "", status.Error(codes.Unauthenticated, "x-user-id header is required")
	}
	return values[0], nil
}
