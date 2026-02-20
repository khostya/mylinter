package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckNoSpecialSymbolsOrEmoji(t *testing.T) {
	allowed := map[rune]struct{}{}

	tests := []struct {
		name    string
		message string
		wantOK  bool
	}{
		{name: "clean", message: "server started", wantOK: true},
		{name: "digits", message: "server 2026 started", wantOK: true},
		{name: "cyrillic", message: "сервер запущен", wantOK: false},
		{name: "emoji", message: "server started 🚀", wantOK: false},
		{name: "punctuation", message: "connection failed!!!", wantOK: false},
		{name: "ellipsis", message: "something went wrong...", wantOK: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			passed, _ := CheckAllowedMessageSymbol(tc.message, allowed)
			assert.Equal(t, tc.wantOK, passed)
		})
	}
}

func TestAllowedSymbols(t *testing.T) {
	allowed := map[rune]struct{}{'$': {}}
	passed, _ := CheckAllowedMessageSymbol("cost is $10", allowed)
	assert.True(t, passed)
}
