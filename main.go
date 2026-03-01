package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/loks1k192/loglint/pkg/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
