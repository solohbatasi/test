package content

import (
	"testing"
	"time"
)

func TestPublicVisibility(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Minute)
	future := now.Add(time.Minute)
	cases := []struct {
		status string
		at     *time.Time
		want   bool
	}{{"draft", &past, false}, {"archived", &past, false}, {"published", &past, true}, {"scheduled", &future, false}, {"scheduled", &past, true}, {"published", nil, false}}
	for _, c := range cases {
		if got := PubliclyVisible(c.status, c.at, now); got != c.want {
			t.Errorf("%s visibility=%v want %v", c.status, got, c.want)
		}
	}
}
func TestSlugNormalization(t *testing.T) {
	if got := Slug("  API & Systems Integration  "); got != "api-systems-integration" {
		t.Fatalf("slug=%q", got)
	}
}
