package casepkg

import "log/slog"

func check() {
	slog.Info("запуск сервера") // want "english-only" "no-special-symbols"
}
