package handlers

import (
	"github.com/kadilabs/kadi-labs/backend/internal/content"
	"testing"
	"time"
)

func TestContentValidation(t *testing.T) {
	future := time.Now().Add(time.Hour)
	badURL := "javascript:alert(1)"
	fields := validateInput(content.Product, content.Input{Name: "Product", Slug: "product", Summary: "A suitable product summary", Status: "scheduled", PublishedAt: &future, ExternalURL: &badURL})
	if _, ok := fields["external_url"]; !ok {
		t.Fatal("unsafe external URL accepted")
	}
	fields = validateInput(content.Product, content.Input{Name: "Product", Slug: "product", Summary: "A suitable product summary", Status: "published"})
	if _, ok := fields["published_at"]; !ok {
		t.Fatal("published content without time accepted")
	}
}
