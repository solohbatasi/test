package users

import (
	"errors"
	"testing"

	authdomain "github.com/kadilabs/kadi-labs/backend/internal/auth"
)

func TestLastSuperAdministratorProtection(t *testing.T) {
	if err := protectLastSuperAdministrator(1, true); !errors.Is(err, authdomain.ErrLastSuperAdmin) {
		t.Fatalf("expected protection, got %v", err)
	}
	if err := protectLastSuperAdministrator(2, true); err != nil {
		t.Fatalf("two administrators should be safe: %v", err)
	}
	if err := protectLastSuperAdministrator(1, false); err != nil {
		t.Fatalf("non-super user should be safe: %v", err)
	}
}
