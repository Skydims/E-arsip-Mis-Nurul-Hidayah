package utils

import "strings"

// IsAdminRole memeriksa apakah role pengguna termasuk Administrator.
func IsAdminRole(role string) bool {
	r := strings.ToLower(strings.TrimSpace(role))
	return r == "admin" || r == "administrator"
}
