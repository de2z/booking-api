package respond

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/de2z/booking-api/core/requestid"
	"github.com/de2z/booking-api/core/response"
	"github.com/de2z/booking-api/internal/middleware"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func TestOK(t *testing.T) {
	route := gin.New()

	route.GET("/x", func(c *gin.Context) {
		OK(c, http.StatusOK, map[string]string{"a": "b"})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	route.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusOK)
	}

	if got, want := w.Body.String(), `{"data":{"a":"b"}}`; got != want {
		t.Errorf("body = %s, want = %s", got, want)
	}
}

func TestError_IncludeRequestID(t *testing.T) {
	route := gin.New()
	route.Use(middleware.RequestID())

	route.GET("/x", func(c *gin.Context) {
		Error(c, http.StatusNotFound, response.CodeNotFound, "item not found")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	route.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusNotFound)
	}
	var body response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal(), error = %v", err)
	}

	if body.Error == nil {
		t.Fatalf("body.Error, error was nil")
	}

	if body.Error.Code != response.CodeNotFound {
		t.Errorf("code = %s, want = %s", body.Error.Code, response.CodeNotFound)
	}

	if body.Error.RequestID == "" {
		t.Errorf("request id = %s", body.Error.RequestID)
	}
	header := w.Header().Get(requestid.Header)

	if header != body.Error.RequestID {
		t.Errorf("request_id = %s, header = %s, want same", body.Error.RequestID, header)
	}

}

func TestError_AbortsChain(t *testing.T) {
	route := gin.New()
	called := false
	h1 := func(c *gin.Context) {
		Error(c, http.StatusNotFound, response.CodeNotFound, "item not found")
	}
	h2 := func(c *gin.Context) {
		called = true
	}
	route.GET("/x", h1, h2)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)

	route.ServeHTTP(w, req)

	if called {
		t.Errorf("h2 was called, want chain aborted after Error")
	}

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusNotFound)
	}
}
