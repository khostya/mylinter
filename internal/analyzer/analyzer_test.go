package analyzer_test

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/khostya/mylinter/internal/analyzer"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	cases := discoverCases(t)
	require.NotEmpty(t, cases)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dir := "testdata"
			path := "./" + tc.name

			if tc.hasGolden {
				analysistest.RunWithSuggestedFixes(t, dir, analyzer.New(), path)
				return
			}

			analysistest.Run(t, dir, analyzer.New(), path)
		})
	}
}

type testCase struct {
	name      string
	hasGolden bool
}

func discoverCases(t *testing.T) []testCase {
	t.Helper()

	baseDir := "testdata"
	entries, err := os.ReadDir(baseDir)
	require.NoError(t, err)

	cases := make([]testCase, 0, len(entries))

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		caseName := entry.Name()
		caseGo := filepath.Join(baseDir, caseName, "case.go")
		goFileExists, statErr := fileExists(caseGo)
		require.NoErrorf(t, statErr, "cannot stat %s: %v", caseGo, statErr)
		require.Truef(t, goFileExists, "test case %q must contain case.go", caseName)

		caseGolden := filepath.Join(baseDir, caseName, "case.go.golden")
		hasGolden, statErr := fileExists(caseGolden)
		require.NoErrorf(t, statErr, "cannot stat %s: %v", caseGolden, statErr)
		cases = append(cases, testCase{name: caseName, hasGolden: hasGolden})
	}

	sort.Slice(cases, func(i, j int) bool {
		return cases[i].name < cases[j].name
	})

	return cases
}

func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}

	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return false, err
}
