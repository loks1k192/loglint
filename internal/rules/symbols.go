package rules

import (
	"go/ast"
	"go/token"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

func isEmoji(r rune) bool {
	return unicode.In(r, unicode.So) ||
		(r >= 0x1F600 && r <= 0x1F64F) ||
		(r >= 0x1F300 && r <= 0x1F5FF) ||
		(r >= 0x1F680 && r <= 0x1F6FF) ||
		(r >= 0x1F900 && r <= 0x1F9FF) ||
		(r >= 0x1FA00 && r <= 0x1FAFF) ||
		(r >= 0x2600 && r <= 0x27BF) ||
		(r >= 0xFE00 && r <= 0xFE0F) ||
		(r >= 0x200D && r <= 0x200D)
}

func CheckSymbols(msg string, lit *ast.BasicLit, pos token.Pos) []analysis.Diagnostic {
	var diags []analysis.Diagnostic

	for _, r := range msg {
		if isEmoji(r) {
			diags = append(diags, analysis.Diagnostic{
				Pos:     pos,
				Message: "log message must not contain emoji",
			})
			break
		}
	}

	trimmed := strings.TrimRightFunc(msg, func(r rune) bool {
		return r == '!' || r == '.' || r == '?'
	})

	hasBadTrailing := false
	trailing := msg[len(trimmed):]
	if strings.Contains(trailing, "!") {
		hasBadTrailing = true
	}
	if strings.Count(trailing, ".") >= 3 {
		hasBadTrailing = true
	}
	if strings.Count(trailing, "?") > 1 {
		hasBadTrailing = true
	}

	if hasBadTrailing && lit != nil {
		fixed := trimmed
		diags = append(diags, analysis.Diagnostic{
			Pos:     pos,
			Message: "log message must not end with excessive punctuation",
			SuggestedFixes: []analysis.SuggestedFix{
				{
					Message: "remove trailing punctuation",
					TextEdits: []analysis.TextEdit{
						{
							Pos:     lit.Pos(),
							End:     lit.End(),
							NewText: []byte(`"` + fixed + `"`),
						},
					},
				},
			},
		})
	}

	return diags
}
