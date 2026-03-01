package rules

import (
	"fmt"
	"go/token"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

func CheckEnglish(msg string, pos token.Pos) []analysis.Diagnostic {
	for _, r := range msg {
		if unicode.IsLetter(r) && !unicode.In(r, unicode.Latin) {
			return []analysis.Diagnostic{
				{
					Pos:     pos,
					Message: fmt.Sprintf("log message must be in English; found non-Latin character %q", r),
				},
			}
		}
	}
	return nil
}
