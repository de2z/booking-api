package middleware

import (
	"log/slog"
	"time"

	"github.com/de2z/booking-api/core/logger"
	"github.com/de2z/booking-api/core/requestid"
	"github.com/gin-gonic/gin"
)

func Logger(log *slog.Logger, skipPaths ...string) gin.HandlerFunc {
	if log == nil {
		log = slog.Default()
	}

	skip := make(map[string]bool)

	for _, path := range skipPaths {
		skip[path] = true
	}
	return func(c *gin.Context) {
		if skip[c.Request.URL.Path] {
			c.Next()
			return
		}

		start := time.Now()
		defer func() {
			status := c.Writer.Status()
			log.LogAttrs(c.Request.Context(), logger.LevelForStatus(status), "http request",
				slog.String("method", c.Request.Method),
				slog.String("route", c.FullPath()),
				slog.String("path", c.Request.URL.Path),
				slog.Int("status", status),
				slog.Duration("duration", time.Since(start)),
				slog.String("ip", c.ClientIP()),
				slog.String("request_id", requestid.FromContext(c.Request.Context())),
				slog.Int("bytes", c.Writer.Size()),
			)
		}()

		c.Next()
	}
}
