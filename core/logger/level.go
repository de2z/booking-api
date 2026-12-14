package logger

import "log/slog"

func LevelForStatus(status int) slog.Level {
	if status >= 500 {
		return slog.LevelError
	} else if status >= 400 {
		return slog.LevelWarn
	}

	return slog.LevelInfo
}
