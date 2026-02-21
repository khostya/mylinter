## Подготовка тестовых данных
```bash
mkdir -p tmp/test
cat > tmp/test/case.go <<'EOF'
package test

import "log/slog"

func check() {
	slog.Info("Hello world")
}
EOF
```

## Локальный запуск

```bash
go test ./...
go run ./cmd/mylinter ./tmp/test/...
go run ./cmd/mylinter --fix ./tmp/test/...
```

## Интеграция с golangci-lint

1. Создать конфиг для сборки кастомного бинаря (`.custom-gcl.yml`):
В репозитории есть готовый пример: `.custom-gcl.yml`.

2. Добавить линтер в конфиг запуска (`.golangci.yml`).
В репозитории есть готовый пример: `custom.golangci.yml`.
3. Собрать и запустить:

```bash
golangci-lint custom
./custom-golangci-lint run -c custom.golangci.yml ./tmp/test/...
./custom-golangci-lint run --fix -c custom.golangci.yml ./tmp/test/...
```
