package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var sensitiveIdents = []string{
	"password", "passwd", "token", "secret",
	"apikey", "api_key", "api_secret",
	"credential", "private_key", "privatekey",
}

var builtinPatterns = []*regexp.Regexp{
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`gh[ps]_[A-Za-z0-9_]{36,}`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]+`),
}

func isSensitiveKeyLiteral(val string) bool {
	lower := strings.ToLower(strings.TrimSpace(val))
	for _, kw := range sensitiveIdents {
		if lower == kw {
			return true
		}
	}
	return false
}

func isSensitiveName(name string) bool {
	lower := strings.ToLower(name)
	for _, kw := range sensitiveIdents {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func CheckSecurity(args []ast.Expr, info *types.Info, customPatterns []*regexp.Regexp, fset *token.FileSet) []analysis.Diagnostic {
	var diags []analysis.Diagnostic

	for _, arg := range args {
		diags = append(diags, checkExpr(arg, info, customPatterns, fset)...)
	}
	return diags
}

func checkExpr(expr ast.Expr, info *types.Info, customPatterns []*regexp.Regexp, fset *token.FileSet) []analysis.Diagnostic {
	var diags []analysis.Diagnostic

	switch e := expr.(type) {
	case *ast.Ident:
		if isSensitiveName(e.Name) {
			diags = append(diags, analysis.Diagnostic{
				Pos:     e.Pos(),
				Message: "potential secret leak: variable name \"" + e.Name + "\" suggests sensitive data",
			})
		}

	case *ast.BasicLit:
		if e.Kind == token.STRING {
			val := strings.Trim(e.Value, "`\"")

			if isSensitiveKeyLiteral(val) {
				diags = append(diags, analysis.Diagnostic{
					Pos:     e.Pos(),
					Message: "potential secret leak: key name \"" + val + "\" suggests sensitive data",
				})
				return diags
			}

			for _, p := range builtinPatterns {
				if p.MatchString(val) {
					diags = append(diags, analysis.Diagnostic{
						Pos:     e.Pos(),
						Message: "potential secret leak: string literal matches a known secret pattern",
					})
					return diags
				}
			}
			for _, p := range customPatterns {
				if p.MatchString(val) {
					diags = append(diags, analysis.Diagnostic{
						Pos:     e.Pos(),
						Message: "potential secret leak: string literal matches custom pattern \"" + p.String() + "\"",
					})
					return diags
				}
			}
		}

	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			if containsSensitiveIdent(e) {
				diags = append(diags, analysis.Diagnostic{
					Pos:     e.Pos(),
					Message: "potential secret leak: string concatenation involves a sensitive variable",
				})
			}
		}

	case *ast.SelectorExpr:
		if isSensitiveName(e.Sel.Name) {
			diags = append(diags, analysis.Diagnostic{
				Pos:     e.Pos(),
				Message: "potential secret leak: field name \"" + e.Sel.Name + "\" suggests sensitive data",
			})
		}

	case *ast.CallExpr:
		for _, a := range e.Args {
			diags = append(diags, checkExpr(a, info, customPatterns, fset)...)
		}
	}

	return diags
}

func containsSensitiveIdent(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return isSensitiveName(e.Name)
	case *ast.SelectorExpr:
		return isSensitiveName(e.Sel.Name)
	case *ast.BinaryExpr:
		return containsSensitiveIdent(e.X) || containsSensitiveIdent(e.Y)
	}
	return false
}
