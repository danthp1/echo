package service_test

import (
	"context"
	"os"
	"testing"

	"google.golang.org/grpc/metadata"
)

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}

// authCtx creates a context with x-user-id metadata for testing.
func authCtx(userID string) context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-user-id", userID))
}

// TestSendMessage_Placeholder ensures the test file compiles and test infrastructure is functional.
func TestSendMessage_Placeholder(t *testing.T) {
	t.Log("messaging_service_test.go stub ready for Plan 06-02 implementation")
}
