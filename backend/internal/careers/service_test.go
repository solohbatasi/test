package careers

import "testing"

func TestSlug(t *testing.T) {
	if got := slug(" Senior Go Engineer "); got != "senior-go-engineer" {
		t.Fatalf("got %q", got)
	}
}
func TestSafeURL(t *testing.T) {
	if safeURL("http://example.com") != nil {
		t.Fatal("http URL accepted")
	}
	if safeURL("https://example.com") == nil {
		t.Fatal("https URL rejected")
	}
}
