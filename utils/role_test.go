package utils

import "testing"

func TestIsAdminRole(t *testing.T) {
	cases := []struct {
		role string
		want bool
	}{
		{"admin", true},
		{"Admin", true},
		{"administrator", true},
		{"  Administrator  ", true},
		{"user", false},
		{"User", false},
		{"", false},
	}

	for _, tc := range cases {
		if got := IsAdminRole(tc.role); got != tc.want {
			t.Errorf("IsAdminRole(%q) = %v, want %v", tc.role, got, tc.want)
		}
	}
}
