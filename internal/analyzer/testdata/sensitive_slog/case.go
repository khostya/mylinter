package casepkg

import "log/slog"

func check() {
	slog.Info("token leaked") // want "no-sensitive-data"
}
