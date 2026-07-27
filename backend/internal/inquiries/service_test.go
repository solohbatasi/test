package inquiries

import "testing"

func TestNormalizeAndHash(t *testing.T) {
	in := Input{FullName: " Ada ", WorkEmail: " ADA@EXAMPLE.COM ", ProjectSummary: " work "}
	normalize(&in)
	if in.WorkEmail != "ada@example.com" || in.FullName != "Ada" {
		t.Fatalf("not normalized: %#v", in)
	}
	if hash("a", "value") == hash("b", "value") {
		t.Fatal("hash secret ignored")
	}
}
