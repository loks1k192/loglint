package rules

import (
	"testing"
)

func TestIsSensitiveName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"password", true},
		{"userPassword", true},
		{"token", true},
		{"authToken", true},
		{"secret", true},
		{"apiKey", true},
		{"api_key", true},
		{"api_secret", true},
		{"credential", true},
		{"private_key", true},
		{"privatekey", true},
		{"username", false},
		{"email", false},
		{"status", false},
		{"count", false},
		{"message", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSensitiveName(tt.name); got != tt.want {
				t.Errorf("isSensitiveName(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestIsSensitiveKeyLiteral(t *testing.T) {
	tests := []struct {
		val  string
		want bool
	}{
		{"password", true},
		{"token", true},
		{"secret", true},
		{"api_key", true},
		{"PASSWORD", true},
		{"  token  ", true},
		{"token validated", false},
		{"user password reset", false},
		{"reset_password_token", false},
		{"status", false},
		{"username", false},
		{"ok", false},
	}

	for _, tt := range tests {
		t.Run(tt.val, func(t *testing.T) {
			if got := isSensitiveKeyLiteral(tt.val); got != tt.want {
				t.Errorf("isSensitiveKeyLiteral(%q) = %v, want %v", tt.val, got, tt.want)
			}
		})
	}
}

func TestContainsSensitiveIdent(t *testing.T) {
	positives := []string{"password", "apiKey", "userToken", "dbSecret"}
	for _, name := range positives {
		if !isSensitiveName(name) {
			t.Errorf("expected %q to be sensitive", name)
		}
	}

	negatives := []string{"name", "age", "host", "port"}
	for _, name := range negatives {
		if isSensitiveName(name) {
			t.Errorf("expected %q to NOT be sensitive", name)
		}
	}
}
