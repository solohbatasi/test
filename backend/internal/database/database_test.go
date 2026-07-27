package database

import (
	"context"
	"strings"
	"testing"
)

func TestOpenFailsCleanlyForInvalidConfiguration(t *testing.T) {
	_, err := Open(context.Background(), "://not-a-database-url", 1, 2)
	if err == nil {
		t.Fatal("Open() expected error")
	}
	if !strings.Contains(err.Error(), "parse database configuration") {
		t.Fatalf("unexpected error: %v", err)
	}
}
