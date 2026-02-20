package casepkg

import "go.uber.org/zap"

func check() {
	logger := zap.NewExample()
	logger.Error("Connection failed") // want "lowercase-start"
}
