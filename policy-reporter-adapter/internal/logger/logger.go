package logger

import (
	"log"
	"os"
)

type Logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	debugLogger *log.Logger
}

func New(level string) *Logger {
	return &Logger{
		infoLogger:  log.New(log.Writer(), "INFO: ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLogger: log.New(log.Writer(), "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile),
		debugLogger: log.New(log.Writer(), "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

// Info logs an informational message
func (l *Logger) Info(message string) {
	l.infoLogger.Println(message)
}

// Error logs an error message
func (l *Logger) Error(message string) {
	l.errorLogger.Println(message)
}

// Debug logs a debug message
func (l *Logger) Debug(message string) {
	l.debugLogger.Println(message)
}

// Fatal logs an error message and exits the program
func (l *Logger) Fatal(message string) {
	l.errorLogger.Println(message)
	os.Exit(1)
}
