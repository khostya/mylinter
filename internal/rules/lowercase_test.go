package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckLowercaseStart(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		message string
		wantOK  bool
	}{
		{name: "good", message: "starting server", wantOK: true},
		{name: "with spaces", message: "   starting server", wantOK: true},
		{name: "uppercase", message: "Starting server", wantOK: false},
		{name: "check start only", message: "starting HTTP server", wantOK: true},
		{name: "no letters", message: "1234", wantOK: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			passed, _ := CheckLowercaseStart(tc.message)
			assert.Equal(t, tc.wantOK, passed)
		})
	}
}
