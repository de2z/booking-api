package requestid

import (
	"context"
	"strings"
	"testing"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"valid", "abc-123", true},
		{"empty", "", false},
		{"repeat", strings.Repeat("a", 65), false},
		{"space", "a b", false},
		{"line", "ab\nINFO fake", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValid(tc.id); got != tc.want {
				t.Errorf("IsValid(%q) = %v, want = %v", tc.id, got, tc.want)
			}
		})
	}
}

func TestNew_ValidAndUnique(t *testing.T) {
	newId1 := New()
	if !IsValid(newId1) {
		t.Errorf("New() id = %s was invalid", newId1)
	}

	newId2 := New()

	if !IsValid(newId2) {
		t.Errorf("New id = %s was invalid", newId2)
	}

	if newId1 == newId2 {
		t.Errorf("New() returned the same id twice: %q", newId1)
	}
}

func TestFromContext_RoundTrip(t *testing.T) {
	id := FromContext(WithContext(t.Context(), "abc"))
	if id != "abc" {
		t.Errorf("FromContext() = %q, want %q", id, "abc")
	}
}

func TestFromContext_Missing(t *testing.T) {
	id := FromContext(context.Background())
	if id != "" {
		t.Errorf("FromContext() = %q, want empty", id)
	}
}
