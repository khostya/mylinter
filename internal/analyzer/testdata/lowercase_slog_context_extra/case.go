package casepkg

import (
	"context"
	"log/slog"
)

func check() {
	ctx := context.Background()

	slog.DebugContext(ctx, "Debug started")     // want "lowercase-start"
	slog.ErrorContext(ctx, "Error happened!!!") // want "lowercase-start" "no-special-symbols"
}
