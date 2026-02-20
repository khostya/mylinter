package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckEnglishOnly(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		message string
		wantOK  bool
	}{
		{name: "english", message: "starting server", wantOK: true},
		{name: "mixed", message: "start сервер", wantOK: false},
		{name: "check letters only", message: "_**starting server.!!#!3", wantOK: true},
		{name: "special characters", message: "_!", wantOK: true},
		{name: "cyrillic", message: "ошибка", wantOK: false},
		{name: "numbers", message: "11", wantOK: true},
		{name: "with spaces", message: "   starting server  ", wantOK: true},
		{name: "chinese", message: "他", wantOK: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			passed, _ := CheckEnglishOnly(tc.message)
			assert.Equal(t, tc.wantOK, passed)
		})
	}
}
