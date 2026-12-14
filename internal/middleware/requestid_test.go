package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/de2z/booking-api/core/requestid"
	"github.com/gin-gonic/gin"
)

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, requestid.FromContext(c.Request.Context()))
	})

	return r
}

func doRequest(r http.Handler, incomingID string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if incomingID != "" {
		req.Header.Set(requestid.Header, incomingID)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	return w
}

func TestRequestID_GenerateWhenMissing(t *testing.T) {
	w := doRequest(newTestRouter(), "")
	if got := w.Header().Get(requestid.Header); got == "" {
		t.Fatalf("X-Request-ID header is empty, want a generated id")
	}
}

func TestRequestID_KeepsValidIncoming(t *testing.T) {
	w := doRequest(newTestRouter(), "abc-123")
	if got := w.Header().Get(requestid.Header); got != "abc-123" {
		t.Errorf("X-Request-ID = %q, want %q", got, "abc-123")
	}
}

func TestRequestID_ReplacesInvalidIncoming(t *testing.T) {
	tests := []struct {
		name     string
		incoming string
	}{
		{"too long", strings.Repeat("a", 65)},
		{"contains new line", "abc\nfake-log-line"},
		{"contains space", "abc 123"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := doRequest(newTestRouter(), tc.incoming)
			if got := w.Header().Get(requestid.Header); got == tc.incoming || got == "" {
				t.Errorf("X-Request-ID = %q, want a new generated id", got)
			}
		})
	}
}

func TestRequestID_AvailableInContext(t *testing.T) {
	w := doRequest(newTestRouter(), "")
	header := w.Header().Get(requestid.Header)
	body := w.Body.String()

	if body != header {
		t.Errorf("id in context = %q, id in header = %q, want equal", body, header)
	}
}
