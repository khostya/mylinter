package casepkg

import (
	"context"
	"log/slog"
)

func check() {
	ctx := context.Background()

	slog.InfoContext(ctx, "Starting server") // want "lowercase-start"

	logger := slog.Default()
	logger.WarnContext(ctx, "Warning happened...") // want "lowercase-start" "no-special-symbols"
}
