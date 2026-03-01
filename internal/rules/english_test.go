package rules

import (
	"testing"
)

func TestCheckEnglish(t *testing.T) {
	tests := []struct {
		name    string
		msg     string
		wantN   int
		wantSub string
	}{
		{
			name:  "english only",
			msg:   "starting server on port 8080",
			wantN: 0,
		},
		{
			name:    "russian text",
			msg:     "запуск сервера",
			wantN:   1,
			wantSub: "non-Latin character",
		},
		{
			name:    "chinese text",
			msg:     "starting 服务器",
			wantN:   1,
			wantSub: "non-Latin character",
		},
		{
			name:  "digits and punctuation",
			msg:   "error 404: not found",
			wantN: 0,
		},
		{
			name:  "empty string",
			msg:   "",
			wantN: 0,
		},
		{
			name:  "latin extended",
			msg:   "cafe resume",
			wantN: 0,
		},
		{
			name:    "mixed latin and cyrillic",
			msg:     "server запущен",
			wantN:   1,
			wantSub: "non-Latin character",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := CheckEnglish(tt.msg, 1)
			if len(diags) != tt.wantN {
				t.Fatalf("got %d diagnostics, want %d", len(diags), tt.wantN)
			}
			if tt.wantN > 0 {
				if got := diags[0].Message; len(tt.wantSub) > 0 {
					if !contains(got, tt.wantSub) {
						t.Errorf("message %q does not contain %q", got, tt.wantSub)
					}
				}
			}
		})
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchString(s, sub)
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
