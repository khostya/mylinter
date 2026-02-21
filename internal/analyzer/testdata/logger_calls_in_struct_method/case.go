package casepkg

import (
	"log/slog"

	"go.uber.org/zap"
)

type service struct {
	slog *slog.Logger
	zap  *zap.Logger
}

func (s service) run() {
	s.slog.Info("Starting service") // want "lowercase-start"
	s.zap.Error("Connection failed") // want "lowercase-start"
}

func check() {
	s := service{
		slog: slog.Default(),
		zap:  zap.NewExample(),
	}
	s.run()
}
