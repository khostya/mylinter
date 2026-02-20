package casepkg

import "log/slog"

func check() {
	slog.Info(`Starting raw`) // want "lowercase-start"
}
