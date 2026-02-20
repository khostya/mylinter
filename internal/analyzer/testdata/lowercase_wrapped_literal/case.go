package casepkg

import "log/slog"

func check() {
	slog.Info(("Starting server")) // want "lowercase-start"
}
