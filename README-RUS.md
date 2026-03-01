# loglint

Линтер статического анализа для Go, проверяющий правила оформления лог-сообщений в библиотеках `log/slog` и `go.uber.org/zap`.

Полностью совместим с [golangci-lint](https://golangci-lint.run/) в качестве модульного плагина.

## Правила

| № | Имя | Описание | Автоисправление |
|---|-----|----------|-----------------|
| 1 | `lowercase` | Лог-сообщения должны начинаться со строчной буквы | Да |
| 2 | `english` | Лог-сообщения должны содержать только английские (латинские) символы | Нет |
| 3 | `symbols` | Запрет эмодзи и избыточных знаков препинания в конце (`!`, `...`) | Да |
| 4 | `security` | Обнаружение утечек чувствительных данных (пароли, токены, ключи AWS и др.) | Нет |

### Поддерживаемые библиотеки

- `log/slog` — все уровни: `Debug`, `Info`, `Warn`, `Error`
- `go.uber.org/zap` — методы `Logger` и `SugaredLogger`: `Debug`, `Info`, `Warn`, `Error`, `Fatal`, `Panic`, `DPanic` (включая варианты с суффиксами `f` и `w`)

## Установка

### Автономный запуск

```bash
go install github.com/loks1k192/loglint@latest
loglint ./...
```

### Интеграция с golangci-lint (кастомная сборка)

1. Создайте файл `.custom-gcl.yml` в корне проекта:

```yaml
version: v1.64.0
plugins:
  - module: "github.com/loks1k192/loglint"
    import: "github.com/loks1k192/loglint/plugin"
    version: latest
```

2. Соберите кастомный бинарник golangci-lint:

```bash
golangci-lint custom
```

3. Добавьте loglint в `.golangci.yml`:

```yaml
linters-settings:
  custom:
    loglint:
      type: "module"
      description: "Log message style checker for slog and zap"

linters:
  enable:
    - loglint
```

4. Запустите:

```bash
./custom-gcl run ./...
```

## Конфигурация

Создайте файл `.loglint.yml`:

```yaml
# Отключение конкретных правил по имени.
disabled_rules:
  - security

# Пользовательские regex-паттерны для правила security.
custom_patterns:
  - "PRIVATE-[A-Z0-9]{32}"
  - "xox[bpras]-[A-Za-z0-9-]+"
```

Укажите путь к файлу конфигурации:

```bash
# Автономный запуск
loglint -loglint.config=.loglint.yml ./...
```

## Примеры использования

### Исходный код

```go
package main

import "log/slog"

func main() {
    password := "hunter2"

    slog.Info("Starting server")              // Правило 1: заглавная буква
    slog.Warn("запуск сервера")               // Правило 2: не английский
    slog.Error("connection failed!!!")         // Правило 3: лишние знаки
    slog.Info("user login", "pwd", password)  // Правило 4: утечка секрета
}
```

### Вывод линтера

```
main.go:7:12: log message must start with a lowercase letter
main.go:8:12: log message must be in English; found non-Latin character 'з'
main.go:9:13: log message must not end with excessive punctuation
main.go:10:43: potential secret leak: variable name "password" suggests sensitive data
```

### Автоисправление (правила 1 и 3)

```bash
loglint -fix ./...
```

После исправления:
```go
slog.Info("starting server")        // было "Starting server"
slog.Error("connection failed")     // было "connection failed!!!"
```

## Разработка

```bash
# Запуск тестов
go test ./...

# Сборка
go build -o loglint .

# Запуск на проекте
./loglint ./...
```

## Лицензия

MIT
