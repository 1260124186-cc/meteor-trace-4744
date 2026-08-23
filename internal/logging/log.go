package logging

import (
	"log/slog"
	"os"
)

type Logger struct{ base *slog.Logger }

func New() Logger                                  { return Logger{base: slog.New(slog.NewJSONHandler(os.Stdout, nil))} }
func (l Logger) Info(message string, args ...any)  { l.base.Info(message, args...) }
func (l Logger) Error(message string, args ...any) { l.base.Error(message, args...) }
func (l Logger) With(args ...any) Logger           { return Logger{base: l.base.With(args...)} }
