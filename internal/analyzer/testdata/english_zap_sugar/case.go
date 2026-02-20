package casepkg

import "go.uber.org/zap"

func check() {
	logger := zap.NewExample()
	sugar := logger.Sugar()
	sugar.Errorf("ошибка: %s", "db") // want "english-only" "no-special-symbols"
}
