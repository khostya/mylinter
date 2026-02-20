package casepkg

import (
	"fmt"
	"log/slog"
)

func check() {
	slog.Info(fmt.Sprintf("Failed on %s", "db")) // want "lowercase-start" "no-special-symbols"
}
