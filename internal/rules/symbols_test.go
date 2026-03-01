package rules

import (
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

func TestCheckSymbols(t *testing.T) {
	makeLit := func(val string) *ast.BasicLit {
		return &ast.BasicLit{Kind: token.STRING, Value: `"` + val + `"`, ValuePos: 1}
	}

	tests := []struct {
		name     string
		msg      string
		wantMsgs []string
	}{
		{
			name:     "trailing exclamation",
			msg:      "something failed!",
			wantMsgs: []string{"excessive punctuation"},
		},
		{
			name:     "trailing triple exclamation",
			msg:      "connection failed!!!",
			wantMsgs: []string{"excessive punctuation"},
		},
		{
			name:     "trailing ellipsis",
			msg:      "loading...",
			wantMsgs: []string{"excessive punctuation"},
		},
		{
			name:     "emoji rocket",
			msg:      "server started \xF0\x9F\x9A\x80",
			wantMsgs: []string{"emoji"},
		},
		{
			name:     "clean message",
			msg:      "server started successfully",
			wantMsgs: nil,
		},
		{
			name:     "single dot is fine",
			msg:      "loading completed.",
			wantMsgs: nil,
		},
		{
			name:     "two dots is fine",
			msg:      "step 1.2",
			wantMsgs: nil,
		},
		{
			name:     "question marks",
			msg:      "what happened??",
			wantMsgs: []string{"excessive punctuation"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lit := makeLit(tt.msg)
			diags := CheckSymbols(tt.msg, lit, 1)
			if len(diags) != len(tt.wantMsgs) {
				t.Fatalf("got %d diagnostics, want %d: %v", len(diags), len(tt.wantMsgs), diags)
			}
			for i, wantSub := range tt.wantMsgs {
				if !strings.Contains(diags[i].Message, wantSub) {
					t.Errorf("diag[%d].Message = %q, want substring %q", i, diags[i].Message, wantSub)
				}
			}
			for _, d := range diags {
				if strings.Contains(d.Message, "punctuation") && len(d.SuggestedFixes) == 0 {
					t.Error("expected SuggestedFix for punctuation diagnostic, got none")
				}
			}
		})
	}
}

func TestIsEmoji(t *testing.T) {
	tests := []struct {
		r    rune
		want bool
	}{
		{'A', false},
		{'1', false},
		{' ', false},
		{'\U0001F680', true},
		{'\U0001F600', true},
		{'\u2764', true},
	}

	for _, tt := range tests {
		got := isEmoji(tt.r)
		if got != tt.want {
			t.Errorf("isEmoji(%U) = %v, want %v", tt.r, got, tt.want)
		}
	}
}
