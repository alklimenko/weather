package log

import (
	"fmt"
	"os"

	"github.com/alklimenko/colorlog"
)

var DefaultLogger Logger

type Logger interface {
	Fatal(msg string)
	Error(msg string)
	Warn(msg string)
	Info(msg string)
	Debug(msg string)
	Fatalf(msg string, v ...any)
	Errorf(msg string, args ...any)
	Warnf(msg string, args ...any)
	Infof(msg string, args ...any)
	Debugf(msg string, args ...any)
}

func init() {
	DefaultLogger = colorlog.New()
}

func Fatal(msg string) {
	DefaultLogger.Fatal(msg)
	os.Exit(1)
}

func Error(msg string) {
	DefaultLogger.Error(msg)
}

func Info(msg string) {
	DefaultLogger.Info(msg)
}

func Debug(msg string) {
	DefaultLogger.Debug(msg)
}

func Warn(msg string) {
	DefaultLogger.Warn(msg)
}

func Fatalf(format string, args ...any) {
	DefaultLogger.Fatalf(format, args...)
	os.Exit(1)
}

func Errorf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	DefaultLogger.Error(msg)
}

func Infof(format string, args ...any) {
	DefaultLogger.Infof(format, args...)
}

func Debugf(format string, args ...any) {
	DefaultLogger.Debugf(format, args...)
}

func Warnf(format string, args ...any) {
	DefaultLogger.Warnf(format, args...)
}
