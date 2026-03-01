package example

import (
	"log/slog"
)

func slogExamples() {
	// ===== Rule 1: lowercase =====

	// ❌ Incorrect — starts with uppercase.
	slog.Info("Starting server on port 8080") // want `log message must start with a lowercase letter`
	slog.Error("Failed to connect to database") // want `log message must start with a lowercase letter`

	// ✅ Correct — starts with lowercase.
	slog.Info("starting server on port 8080")
	slog.Error("failed to connect to database")

	// ===== Rule 2: english only =====

	// ❌ Incorrect — Russian text.
	slog.Info("запуск сервера")            // want `log message must be in English`
	slog.Error("ошибка подключения к базе данных") // want `log message must be in English`

	// ✅ Correct — English text.
	slog.Info("starting server")
	slog.Error("failed to connect to database")

	// ===== Rule 3: symbols and emoji =====

	// ❌ Incorrect — emoji in message.
	slog.Info("server started \xF0\x9F\x9A\x80") // want `log message must not contain emoji`

	// ❌ Incorrect — excessive punctuation.
	slog.Error("connection failed!!!") // want `log message must not end with excessive punctuation`
	slog.Warn("something went wrong...") // want `log message must not end with excessive punctuation`

	// ✅ Correct — clean messages.
	slog.Info("server started")
	slog.Error("connection failed")
	slog.Warn("something went wrong")

	// ===== Rule 4: security =====

	// ❌ Incorrect — sensitive variable in concatenation.
	password := "hunter2"
	_ = password
	apiKey := "some-key"
	_ = apiKey
	token := "some-token"
	_ = token

	slog.Info("user password: " + password) // want `potential secret leak: string concatenation involves a sensitive variable`
	slog.Debug("api_key=" + apiKey)          // want `potential secret leak: string concatenation involves a sensitive variable`
	slog.Info("token: " + token)             // want `potential secret leak: string concatenation involves a sensitive variable`

	// ❌ Incorrect — sensitive variable as argument.
	slog.Info("login", "password", password) // want `potential secret leak: key name "password" suggests sensitive data` `potential secret leak: variable name "password" suggests sensitive data`

	// ❌ Incorrect — AWS key pattern in literal.
	slog.Info("key", "aws", "AKIAIOSFODNN7EXAMPLE") // want `potential secret leak: string literal matches a known secret pattern`

	// ✅ Correct — no sensitive data.
	slog.Info("user authenticated successfully")
	slog.Debug("api request completed")
	slog.Info("token validated")
	slog.Info("request completed", "status", 200)
}
