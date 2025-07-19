package logger

import (
	"log"
	"os"
)

type Logger struct {
	verbose bool
	infoLog *log.Logger
	errLog  *log.Logger
}

func New(verbose bool) *Logger {
	return &Logger{
		verbose: verbose,
		infoLog: log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime),
		errLog:  log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime),
	}
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.infoLog.Printf(format, args...)
}

func (l *Logger) Debug(format string, args ...interface{}) {
	if l.verbose {
		l.infoLog.Printf("DEBUG: "+format, args...)
	}
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.errLog.Printf(format, args...)
}

func (l *Logger) Fatal(format string, args ...interface{}) {
	l.errLog.Printf(format, args...)
	os.Exit(1)
}

func (l *Logger) Progress(current, total int, item string) {
	// Show progress every 50 items or at completion
	if current%50 == 0 || current == total {
		l.Info("Processing articles: %d/%d completed", current, total)
	}
}
