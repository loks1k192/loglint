package zap

type Field struct{}

func String(key, val string) Field { return Field{} }

type Logger struct{}

func NewNop() *Logger { return &Logger{} }

func (l *Logger) Debug(msg string, fields ...Field)  {}
func (l *Logger) Info(msg string, fields ...Field)   {}
func (l *Logger) Warn(msg string, fields ...Field)   {}
func (l *Logger) Error(msg string, fields ...Field)  {}
func (l *Logger) Fatal(msg string, fields ...Field)  {}
func (l *Logger) Panic(msg string, fields ...Field)  {}
func (l *Logger) DPanic(msg string, fields ...Field) {}

type SugaredLogger struct{}

func (l *Logger) Sugar() *SugaredLogger { return &SugaredLogger{} }

func (s *SugaredLogger) Debug(args ...interface{})                          {}
func (s *SugaredLogger) Debugf(template string, args ...interface{})        {}
func (s *SugaredLogger) Debugw(msg string, keysAndValues ...interface{})    {}
func (s *SugaredLogger) Info(args ...interface{})                           {}
func (s *SugaredLogger) Infof(template string, args ...interface{})         {}
func (s *SugaredLogger) Infow(msg string, keysAndValues ...interface{})     {}
func (s *SugaredLogger) Warn(args ...interface{})                           {}
func (s *SugaredLogger) Warnf(template string, args ...interface{})         {}
func (s *SugaredLogger) Warnw(msg string, keysAndValues ...interface{})     {}
func (s *SugaredLogger) Error(args ...interface{})                          {}
func (s *SugaredLogger) Errorf(template string, args ...interface{})        {}
func (s *SugaredLogger) Errorw(msg string, keysAndValues ...interface{})    {}
func (s *SugaredLogger) Fatal(args ...interface{})                          {}
func (s *SugaredLogger) Fatalf(template string, args ...interface{})        {}
func (s *SugaredLogger) Fatalw(msg string, keysAndValues ...interface{})    {}
func (s *SugaredLogger) Panic(args ...interface{})                          {}
func (s *SugaredLogger) Panicf(template string, args ...interface{})        {}
func (s *SugaredLogger) Panicw(msg string, keysAndValues ...interface{})    {}
func (s *SugaredLogger) DPanic(args ...interface{})                         {}
func (s *SugaredLogger) DPanicf(template string, args ...interface{})       {}
func (s *SugaredLogger) DPanicw(msg string, keysAndValues ...interface{})   {}
