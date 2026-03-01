package zapexample

import (
	"go.uber.org/zap"
)

func zapLoggerExamples() {
	logger := zap.NewNop()

	// ===== Rule 1: lowercase =====

	// ❌ Incorrect — starts with uppercase.
	logger.Info("Starting server")  // want `log message must start with a lowercase letter`
	logger.Error("Failed to connect") // want `log message must start with a lowercase letter`
	logger.Fatal("Server crashed")   // want `log message must start with a lowercase letter`

	// ✅ Correct — starts with lowercase.
	logger.Info("starting server")
	logger.Debug("connecting to database")

	// ===== Rule 2: english only =====

	// ❌ Incorrect — Russian text.
	logger.Warn("запуск сервера") // want `log message must be in English`

	// ✅ Correct — English text.
	logger.Warn("starting server")

	// ===== Rule 3: symbols =====

	// ❌ Incorrect — excessive punctuation.
	logger.Error("connection failed!!!") // want `log message must not end with excessive punctuation`
	logger.Panic("critical error...")    // want `log message must not end with excessive punctuation`

	// ✅ Correct — clean messages.
	logger.Error("connection failed")
	logger.DPanic("critical error")

	// ===== Rule 4: security =====

	// ❌ Incorrect — sensitive data in concatenation.
	secret := "my-secret"
	_ = secret
	logger.Info("secret: " + secret) // want `potential secret leak: string concatenation involves a sensitive variable`

	// ❌ Incorrect — sensitive field name.
	logger.Info("auth", zap.String("password", "hunter2")) // want `potential secret leak: key name "password" suggests sensitive data`

	// ✅ Correct — no sensitive data.
	logger.Info("user authenticated successfully")
	logger.Info("request completed", zap.String("status", "ok"))
}

func zapSugaredExamples() {
	sugar := zap.NewNop().Sugar()

	// ===== Sugared Logger: f and w variants =====

	// ❌ Incorrect — uppercase in Infof.
	sugar.Infof("Starting process %d", 42) // want `log message must start with a lowercase letter`

	// ❌ Incorrect — uppercase in Warnw.
	sugar.Warnw("Database error", "retry", 3) // want `log message must start with a lowercase letter`

	// ❌ Incorrect — Russian in Debugw.
	sugar.Debugw("ошибка подключения", "host", "localhost") // want `log message must be in English`

	// ❌ Incorrect — punctuation in Errorf.
	sugar.Errorf("operation failed!!!") // want `log message must not end with excessive punctuation`

	// ✅ Correct — clean sugared calls.
	sugar.Infof("starting process %d", 42)
	sugar.Warnw("database error", "retry", 3)
	sugar.Debugf("connecting to %s", "localhost")
}
