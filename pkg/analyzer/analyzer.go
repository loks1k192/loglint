package analyzer

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/loks1k192/loglint/internal/config"
	"github.com/loks1k192/loglint/internal/visitor"
)

var configPath string

var Analyzer = &analysis.Analyzer{
	Name:     "loglint",
	Doc:      "checks log message formatting rules for slog and zap",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func init() {
	Analyzer.Flags.StringVar(&configPath, "config", "", "path to loglint YAML config file")
}

func run(pass *analysis.Pass) (interface{}, error) {
	cfg := config.Load(configPath)
	diags := visitor.Run(pass, cfg)
	for _, d := range diags {
		pass.Report(d)
	}
	return nil, nil
}
