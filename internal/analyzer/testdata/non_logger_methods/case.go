package casepkg

type customLogger struct{}

func (customLogger) Info(msg string, args ...any) {}
func (customLogger) Warn(msg string, args ...any) {}

func check() {
	logger := customLogger{}

	logger.Info("Ошибка!!!")
	logger.Warn("Another Message!!!")
}
