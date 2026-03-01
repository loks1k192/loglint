package visitor

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/loks1k192/loglint/internal/config"
	"github.com/loks1k192/loglint/internal/rules"
)

var logMethods = map[string]bool{
	"Debug":  true,
	"Info":   true,
	"Warn":   true,
	"Error":  true,
	"Fatal":  true,
	"Panic":  true,
	"DPanic": true,
}

func isLogMethod(name string) bool {
	if logMethods[name] {
		return true
	}
	if len(name) > 1 {
		suffix := name[len(name)-1]
		if suffix == 'f' || suffix == 'w' {
			base := name[:len(name)-1]
			return logMethods[base]
		}
	}
	return false
}

const slogPkgPath = "log/slog"
const zapPkgPath = "go.uber.org/zap"

func isSlogOrZap(fn *types.Func) bool {
	pkg := fn.Pkg()
	if pkg == nil {
		return false
	}
	path := pkg.Path()
	return path == slogPkgPath || strings.HasPrefix(path, zapPkgPath)
}

func Run(pass *analysis.Pass, cfg *config.Config) []analysis.Diagnostic {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	var customPatterns []*regexp.Regexp
	for _, p := range cfg.CustomPatterns {
		re, err := regexp.Compile(p)
		if err == nil {
			customPatterns = append(customPatterns, re)
		}
	}

	var diags []analysis.Diagnostic

	nodeFilter := []ast.Node{(*ast.CallExpr)(nil)}
	insp.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		methodName, fn := resolveCallee(call, pass.TypesInfo)
		if fn == nil || !isLogMethod(methodName) || !isSlogOrZap(fn) {
			return
		}

		if len(call.Args) == 0 {
			return
		}

		msgArg := call.Args[0]
		msg, lit := extractStringValue(msgArg)

		pos := msgArg.Pos()

		if msg != "" {
			if cfg.IsRuleEnabled("lowercase") {
				diags = append(diags, rules.CheckLowercase(msg, lit, pos)...)
			}

			if cfg.IsRuleEnabled("english") {
				diags = append(diags, rules.CheckEnglish(msg, pos)...)
			}

			if cfg.IsRuleEnabled("symbols") {
				diags = append(diags, rules.CheckSymbols(msg, lit, pos)...)
			}
		}

		if cfg.IsRuleEnabled("security") {
			diags = append(diags, rules.CheckSecurity(call.Args, pass.TypesInfo, customPatterns, pass.Fset)...)
		}
	})

	return diags
}

func resolveCallee(call *ast.CallExpr, info *types.Info) (string, *types.Func) {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		sel := info.Selections[fun]
		if sel != nil {
			if fn, ok := sel.Obj().(*types.Func); ok {
				return fun.Sel.Name, fn
			}
		}
		if obj, ok := info.Uses[fun.Sel]; ok {
			if fn, ok := obj.(*types.Func); ok {
				return fun.Sel.Name, fn
			}
		}

	case *ast.Ident:
		if obj, ok := info.Uses[fun]; ok {
			if fn, ok := obj.(*types.Func); ok {
				return fun.Name, fn
			}
		}
	}
	return "", nil
}

func extractStringValue(expr ast.Expr) (string, *ast.BasicLit) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", nil
	}
	val, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", nil
	}
	return val, lit
}
