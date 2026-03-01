package analyzer_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/loks1k192/loglint/pkg/analyzer"
)

func TestAnalyzerSlog(t *testing.T) {
	testdata := testdataDir(t)
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "example")
}

func TestAnalyzerZap(t *testing.T) {
	testdata := testdataDir(t)
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "zapexample")
}

func testdataDir(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("unable to determine test file path")
	}
	return filepath.Join(filepath.Dir(filename), "..", "..", "testdata")
}
