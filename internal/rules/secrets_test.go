package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSensitiveChecker(t *testing.T) {
	t.Parallel()

	checker, err := NewSensitiveChecker([]string{"password", "token"}, []string{`(?i)api[-_ ]?key`})
	require.NoError(t, err)

	tests := []struct {
		name    string
		message string
		wantOK  bool
	}{
		{name: "clean", message: "user authenticated", wantOK: true},
		{name: "keyword", message: "token validated", wantOK: false},
		{name: "keyword with colon", message: "token: abc123", wantOK: false},
		{name: "keyword with equal", message: "token=abc123", wantOK: false},
		{name: "regex", message: "API key rotated", wantOK: false},
		{name: "contains", message: "tokenized", wantOK: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			passed, _ := checker.Check(tc.message)
			assert.Equal(t, tc.wantOK, passed)
		})
	}
}

func TestSensitiveCheckerInvalidPattern(t *testing.T) {
	t.Parallel()

	_, err := NewSensitiveChecker([]string{"token"}, []string{"("})
	require.Error(t, err)
}
