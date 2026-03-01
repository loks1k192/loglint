# loglint

A Go static analysis linter that enforces log message conventions for `log/slog` and `go.uber.org/zap`.

Fully compatible with [golangci-lint](https://golangci-lint.run/) as a module plugin.

## Rules

| Rule | Name | Description | Auto-fix |
|------|------|-------------|----------|
| 1 | `lowercase` | Log messages must start with a lowercase letter | Yes |
| 2 | `english` | Log messages must contain only English (Latin) characters | No |
| 3 | `symbols` | No emoji or excessive trailing punctuation (`!`, `...`) | Yes |
| 4 | `security` | Detects potential secret leaks (passwords, tokens, AWS keys, etc.) | No |

### Supported libraries

- `log/slog` — all levels: `Debug`, `Info`, `Warn`, `Error`
- `go.uber.org/zap` — `Logger` and `SugaredLogger` methods: `Debug`, `Info`, `Warn`, `Error`, `Fatal`, `Panic`, `DPanic` (including `f` and `w` variants)

## Installation

### Standalone

```bash
go install github.com/loks1k192/loglint@latest
loglint ./...
```

### With golangci-lint (custom build)

1. Create a `.custom-gcl.yml` in your project root:

```yaml
version: v1.64.0
plugins:
  - module: "github.com/loks1k192/loglint"
    import: "github.com/loks1k192/loglint/plugin"
    version: latest
```

2. Build a custom golangci-lint binary:

```bash
golangci-lint custom
```

3. Add loglint to your `.golangci.yml`:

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

4. Run:

```bash
./custom-gcl run ./...
```

## Configuration

Create a `.loglint.yml` file:

```yaml
# Disable specific rules by name.
disabled_rules:
  - security

# Add custom regex patterns for the security rule.
custom_patterns:
  - "PRIVATE-[A-Z0-9]{32}"
  - "xox[bpras]-[A-Za-z0-9-]+"
```

Pass the config file path:

```bash
# Standalone
loglint -loglint.config=.loglint.yml ./...
```

## Usage examples

### Input code

```go
package main

import "log/slog"

func main() {
    password := "hunter2"

    slog.Info("Starting server")              // Rule 1: uppercase
    slog.Warn("запуск сервера")               // Rule 2: non-English
    slog.Error("connection failed!!!")         // Rule 3: punctuation
    slog.Info("user login", "pwd", password)  // Rule 4: sensitive var
}
```

### Linter output

```
main.go:7:12: log message must start with a lowercase letter
main.go:8:12: log message must be in English; found non-Latin character 'з'
main.go:9:13: log message must not end with excessive punctuation
main.go:10:43: potential secret leak: variable name "password" suggests sensitive data
```

### Auto-fix (rules 1 and 3)

```bash
loglint -fix ./...
```

After fix:
```go
slog.Info("starting server")        // was "Starting server"
slog.Error("connection failed")     // was "connection failed!!!"
```

## Development

```bash
# Run tests
go test ./...

# Build
go build -o loglint .

# Run on a project
./loglint ./...
```

## License

MIT
