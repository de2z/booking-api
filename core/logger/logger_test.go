package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNew_JSONIncludeBaseAttr(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, Options{
		Level:   slog.LevelDebug,
		Format:  "json",
		AppName: "test-app",
		Env:     "development",
	})

	log.Info("hello", "key", "value")

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, buf.String())
	}

	if got["app"] != "test-app" || got["msg"] != "hello" || got["key"] != "value" {
		t.Errorf("unexpected log: %v", got)
	}
}

func TestNew_LevelInfo(t *testing.T) {
	var buf bytes.Buffer

	log := New(&buf, Options{
		Level:   slog.LevelInfo,
		Format:  "json",
		AppName: "test-app",
		Env:     "development",
	})

	log.Debug("should not appear")

	if buf.Len() != 0 {
		t.Errorf("debug log should be filtered at info level, got: %s", buf.String())
	}
}

func TestNew_TextIncludeBaseAttr(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, Options{
		Level:   slog.LevelDebug,
		Format:  "text",
		AppName: "test-app",
		Env:     "development",
	})

	log.Info("hello", "key", "value")

	out := buf.String()
	for _, val := range []string{"msg=hello", "app=test-app", "env=development", "key=value"} {
		if !strings.Contains(out, val) {
			t.Errorf("missing %q in %q", val, out)
		}
	}
}

func TestNew_UnknownFormatFallsBackToJSON(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, Options{
		Level:   slog.LevelDebug,
		Format:  "xml",
		AppName: "test-app",
		Env:     "development",
	})

	log.Info("hello", "key", "value")

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, buf.String())
	}

	if got["app"] != "test-app" || got["msg"] != "hello" || got["key"] != "value" {
		t.Errorf("unexpected log: %v", got)
	}

}
