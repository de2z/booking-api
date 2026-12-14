package logger

import (
	"io"
	"log/slog"
)

type Options struct {
	Level   slog.Level
	Format  string
	AppName string
	Env     string
}

func New(w io.Writer, opts Options) *slog.Logger {

	ho := &slog.HandlerOptions{
		Level: opts.Level,
	}

	var handler slog.Handler

	switch opts.Format {
	case "text":
		handler = slog.NewTextHandler(w, ho)
	default:
		handler = slog.NewJSONHandler(w, ho)
	}

	return slog.New(handler).With("app", opts.AppName, "env", opts.Env)
}
