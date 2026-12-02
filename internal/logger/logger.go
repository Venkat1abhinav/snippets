package logger

import (
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
)

func LoadLogger() *slog.Logger {
	// return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	// 	Level:     slog.LevelInfo,
	// 	AddSource: true,
	// }))

	w := os.Stderr

	// Create a new logger
	logger := slog.New(tint.NewTextHandler(w, &tint.Options{
		Level:      slog.LevelDebug,
		NoColor:    !isatty.IsTerminal(w.Fd()),
		TimeFormat: time.Kitchen,
		AddSource:  true,
	}))

	// Set global logger with custom option

	return logger
}
