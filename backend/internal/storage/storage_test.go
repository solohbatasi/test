package storage

import (
	"context"
	"io"
	"strings"
	"testing"
)

func TestLocalRoundTripAndTraversalProtection(t *testing.T) {
	s, e := NewLocal(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Put(context.Background(), "private/test.txt", strings.NewReader("safe")); e != nil {
		t.Fatal(e)
	}
	r, e := s.Open(context.Background(), "private/test.txt")
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	b, _ := io.ReadAll(r)
	if string(b) != "safe" {
		t.Fatalf("got %q", b)
	}
	if e = s.Put(context.Background(), "../escape", strings.NewReader("no")); e == nil {
		t.Fatal("expected traversal rejection")
	}
}
func TestRandomKeyDoesNotReuseOriginalName(t *testing.T) {
	a, e := RandomKey("private/cv", ".pdf")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := RandomKey("private/cv", ".pdf")
	if a == b || !strings.HasSuffix(a, ".pdf") {
		t.Fatalf("invalid randomized keys %q %q", a, b)
	}
}
