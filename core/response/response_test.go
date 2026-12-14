package response

import (
	"encoding/json"
	"testing"
)

func TestOK(t *testing.T) {
	ok := OK(map[string]string{"status": "ok"})

	okData, err := json.Marshal(ok)

	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	want := "{\"data\":{\"status\":\"ok\"}}"

	if string(okData) != want {
		t.Fatalf("got %s, want %s", string(okData), want)
	}
}

func TestFail(t *testing.T) {
	f := Fail("not_found", "route not found", "abc")

	fData, err := json.Marshal(f)

	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	want := "{\"error\":{\"code\":\"not_found\",\"message\":\"route not found\",\"request_id\":\"abc\"}}"

	if string(fData) != want {
		t.Fatalf("got %s, want %s", string(fData), want)
	}
}

func TestFail_WithoutRequestID(t *testing.T) {
	f := Fail("not_found", "route not found", "")

	fData, err := json.Marshal(f)

	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	want := "{\"error\":{\"code\":\"not_found\",\"message\":\"route not found\"}}"

	if string(fData) != want {
		t.Fatalf("got %s, want %s", string(fData), want)
	}
}
