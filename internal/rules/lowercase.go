package rules

import (
	"go/ast"
	"go/token"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

func CheckLowercase(msg string, lit *ast.BasicLit, pos token.Pos) []analysis.Diagnostic {
	if len(msg) == 0 {
		return nil
	}
	r, size := utf8.DecodeRuneInString(msg)
	if r == utf8.RuneError || !unicode.IsUpper(r) {
		return nil
	}

	fixed := string(unicode.ToLower(r)) + msg[size:]

	return []analysis.Diagnostic{
		{
			Pos:     pos,
			Message: "log message must start with a lowercase letter",
			SuggestedFixes: []analysis.SuggestedFix{
				{
					Message: "lowercase the first letter",
					TextEdits: []analysis.TextEdit{
						{
							Pos:     lit.Pos(),
							End:     lit.End(),
							NewText: []byte(`"` + fixed + `"`),
						},
					},
				},
			},
		},
	}
}
