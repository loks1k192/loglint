package rules

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestCheckLowercase(t *testing.T) {
	lit := &ast.BasicLit{Kind: token.STRING, Value: `"Starting server"`, ValuePos: 1}

	tests := []struct {
		name    string
		msg     string
		lit     *ast.BasicLit
		wantN   int
		wantMsg string
	}{
		{
			name:    "uppercase first letter",
			msg:     "Starting server",
			lit:     lit,
			wantN:   1,
			wantMsg: "log message must start with a lowercase letter",
		},
		{
			name:  "lowercase first letter",
			msg:   "starting server",
			lit:   lit,
			wantN: 0,
		},
		{
			name:  "empty string",
			msg:   "",
			lit:   lit,
			wantN: 0,
		},
		{
			name:  "digit first",
			msg:   "42 errors found",
			lit:   lit,
			wantN: 0,
		},
		{
			name:    "unicode uppercase",
			msg:     "Achtung",
			lit:     lit,
			wantN:   1,
			wantMsg: "log message must start with a lowercase letter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := CheckLowercase(tt.msg, tt.lit, 1)
			if len(diags) != tt.wantN {
				t.Fatalf("got %d diagnostics, want %d", len(diags), tt.wantN)
			}
			if tt.wantN > 0 && diags[0].Message != tt.wantMsg {
				t.Errorf("message = %q, want %q", diags[0].Message, tt.wantMsg)
			}
			if tt.wantN > 0 && len(diags[0].SuggestedFixes) == 0 {
				t.Error("expected SuggestedFix, got none")
			}
		})
	}
}
