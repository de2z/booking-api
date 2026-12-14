package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/de2z/booking-api/core/requestid"
	"github.com/gin-gonic/gin"
)

func newLoggerTestRouter(buf *bytes.Buffer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewJSONHandler(buf, nil))

	r := gin.New()

	r.Use(RequestID(), Logger(log, "/healthz"))

	r.GET("/ok", func(c *gin.Context) {
		c.JSON(http.StatusOK, map[string]any{"status": "ok"})
	})

	r.GET("/fail", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, map[string]any{"status": "internal server error"})
	})

	return r
}

func parseLog(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	m := make(map[string]any)
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("Parse log: %v", err)
	}

	return m
}

func TestLogger_LogSuccessfulRequest(t *testing.T) {
	var buf bytes.Buffer
	r := newLoggerTestRouter(&buf)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ok", nil))

	m := parseLog(t, &buf)

	if m["status"] != float64(http.StatusOK) {
		t.Fatalf("Logger status=%v, want=200", m["status"])
	}

	if m["route"] != "/ok" {
		t.Fatalf("Logger path=%v, want=/ok", m["route"])
	}

	if m["level"] != "INFO" {
		t.Fatalf("Logger level=%v, want=INFO", m["level"])
	}

}

func TestLogger_ServerErrorIsError(t *testing.T) {
	var buf bytes.Buffer
	r := newLoggerTestRouter(&buf)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/fail", nil))

	m := parseLog(t, &buf)

	if m["status"] != float64(http.StatusInternalServerError) {
		t.Fatalf("Logger status=%v, want=500", m["status"])
	}

	if m["route"] != "/fail" {
		t.Fatalf("Logger path=%v, want=/fail", m["route"])
	}

	if m["level"] != "ERROR" {
		t.Fatalf("Logger level=%v, want=ERROR", m["level"])
	}
}

func TestLogger_NotFoundIsWarn(t *testing.T) {
	var buf bytes.Buffer
	r := newLoggerTestRouter(&buf)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/not-found", nil))

	m := parseLog(t, &buf)

	if m["status"] != float64(http.StatusNotFound) {
		t.Fatalf("Logger status=%v, want=404", m["status"])
	}

	if m["path"] != "/not-found" {
		t.Fatalf("Logger path=%v, want=/not-found", m["path"])
	}

	if m["level"] != "WARN" {
		t.Fatalf("Logger level=%v, want=WARN", m["level"])
	}
}

func TestLogger_SkipPaths(t *testing.T) {
	var buf bytes.Buffer
	r := newLoggerTestRouter(&buf)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if buf.Len() != 0 {
		t.Fatalf("Logger skip path")
	}
}

func TestLogger_IncludeRequestID(t *testing.T) {
	var buf bytes.Buffer
	r := newLoggerTestRouter(&buf)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ok", nil))

	m := parseLog(t, &buf)

	want := w.Header().Get(requestid.Header)

	if m["request_id"] != want {
		t.Fatalf("Logger request_id=%s", m["request_id"])
	}

	if m["status"] != float64(http.StatusOK) {
		t.Fatalf("Logger status=%v, want=200", m["status"])
	}

	if m["route"] != "/ok" {
		t.Fatalf("Logger path=%v, want=/ok", m["route"])
	}

	if m["level"] != "INFO" {
		t.Fatalf("Logger level=%v, want=INFO", m["level"])
	}
}
