package casepkg

import "log/slog"

func check() {
	slog.Warn("something went wrong...") // want "no-special-symbols"
}
