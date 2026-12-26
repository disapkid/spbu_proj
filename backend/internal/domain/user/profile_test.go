package user

import "testing"

func TestProfileIsAdmin(t *testing.T) {
	if !(Profile{Role: "admin"}).IsAdmin() {
		t.Fatal("expected role 'admin' to be admin")
	}
	for _, role := range []string{"", "Доцент", "Admin", "admin "} {
		if (Profile{Role: role}).IsAdmin() {
			t.Fatalf("did not expect role %q to be admin", role)
		}
	}
}
