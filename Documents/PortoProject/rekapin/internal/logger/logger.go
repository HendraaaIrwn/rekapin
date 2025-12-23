package logger

import (
	"log"
	"os"
)

type Logger struct {
	inner *log.Logger
}

func New(env string) *Logger {
	flags := log.LstdFlags
	if env == "development" {
		flags = log.LstdFlags | log.Lshortfile
	}
	return &Logger{inner: log.New(os.Stdout, "", flags)}
}

func (l *Logger) Infof(format string, args ...any) {
	l.inner.Printf("INFO "+format, args...)
}

func (l *Logger) Errorf(format string, args ...any) {
	l.inner.Printf("ERROR "+format, args...)
}
