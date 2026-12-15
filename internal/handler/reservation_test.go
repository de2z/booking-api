package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/de2z/booking-api/core/response"
	"github.com/de2z/booking-api/internal/reservation"
	"github.com/gin-gonic/gin"
)

const reservationsURL = "/reservations"

type fakeReservationService struct {
	reservation reservation.Reservation
	err         error
}

func (f *fakeReservationService) Create(ctx context.Context, in reservation.CreateInput) (reservation.Reservation, error) {
	return f.reservation, f.err
}

func newReservationRouter(svc ReservationService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewReservationHandler(svc)
	r := gin.New()
	r.POST(reservationsURL, h.Create)
	return r
}

func TestReservationHandler_Create_InvalidJson(t *testing.T) {
	svc := &fakeReservationService{}

	r := newReservationRouter(svc)

	body := `{"customer_name":`
	req := httptest.NewRequest(http.MethodPost, reservationsURL, strings.NewReader(body))

	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusBadRequest)
	}

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
	}

	if res.Error == nil {
		t.Fatalf("error = nil, want error object; body = %s", w.Body.String())
	}

	if res.Error.Code != response.CodeBadRequest {
		t.Errorf("error code = %q, want = %q", res.Error.Code, response.CodeBadRequest)
	}
}

func TestReservationHandler_Create_InvalidRequest(t *testing.T) {
	svc := &fakeReservationService{err: fmt.Errorf("%w: customer_name is required", reservation.ErrInvalidInput)}

	r := newReservationRouter(svc)

	body := `{"customer_name":"budi","product_id":1,"quantity":2}`
	req := httptest.NewRequest(http.MethodPost, reservationsURL, strings.NewReader(body))

	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusBadRequest)
	}

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
	}

	if res.Error == nil {
		t.Fatalf("error = nil, want error object; body = %s", w.Body.String())
	}

	if res.Error.Code != response.CodeBadRequest {
		t.Errorf("error code = %q, want = %q", res.Error.Code, response.CodeBadRequest)
	}

	if !strings.Contains(res.Error.Message, "customer_name is required") {
		t.Errorf("errorMsg = %s, want contains = %s", res.Error.Message, "customer_name is required")
	}
}

func TestReservationHandler_Create_ProductNotFound(t *testing.T) {
	svc := &fakeReservationService{err: fmt.Errorf("%w: product not found", reservation.ErrProductNotFound)}

	r := newReservationRouter(svc)

	body := `{"customer_name":"budi","product_id":1,"quantity":2}`
	req := httptest.NewRequest(http.MethodPost, reservationsURL, strings.NewReader(body))

	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusNotFound)
	}

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
	}

	if res.Error == nil {
		t.Fatalf("error = nil, want error object; body = %s", w.Body.String())
	}

	if res.Error.Code != response.CodeNotFound {
		t.Errorf("error code = %q, want = %q", res.Error.Code, response.CodeNotFound)
	}

	if !strings.Contains(res.Error.Message, "product not found") {
		t.Errorf("errorMsg = %s, want contains = %s", res.Error.Message, "product not found")
	}
}

func TestReservationHandler_Create_InsufficientStock(t *testing.T) {
	svc := &fakeReservationService{err: fmt.Errorf("%w: insufficient stock", reservation.ErrInsufficientStock)}

	r := newReservationRouter(svc)

	body := `{"customer_name":"budi","product_id":1,"quantity":2}`
	req := httptest.NewRequest(http.MethodPost, reservationsURL, strings.NewReader(body))

	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusConflict)
	}

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
	}

	if res.Error == nil {
		t.Fatalf("error = nil, want error object; body = %s", w.Body.String())
	}

	if res.Error.Code != CodeInsufficientStock {
		t.Errorf("error code = %q, want = %q", res.Error.Code, CodeInsufficientStock)
	}

	if !strings.Contains(res.Error.Message, "insufficient stock") {
		t.Errorf("errorMsg = %s, want contains = %s", res.Error.Message, "insufficient stock")
	}
}

func TestReservationHandler_Create_InternalError(t *testing.T) {
	secret := "db exploded"
	svc := &fakeReservationService{err: errors.New(secret)}

	r := newReservationRouter(svc)

	body := `{"customer_name":"budi","product_id":1,"quantity":2}`
	req := httptest.NewRequest(http.MethodPost, reservationsURL, strings.NewReader(body))

	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusInternalServerError)
	}

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
	}

	if res.Error == nil {
		t.Fatalf("error = nil, want error object; body = %s", w.Body.String())
	}

	if res.Error.Code != response.CodeInternal {
		t.Errorf("error code = %q, want = %q", res.Error.Code, response.CodeInternal)
	}

	if strings.Contains(res.Error.Message, secret) {
		t.Errorf("internal error leaked to client: %q", res.Error.Message)
	}
}

func TestReservation_Create_Valid(t *testing.T) {
	svc := &fakeReservationService{reservation: reservation.Reservation{ID: 1, ProductID: 1, CustomerName: "budi", Quantity: 2, Status: reservation.StatusPending}}

	r := newReservationRouter(svc)

	body := `{"customer_name":"budi","product_id":1,"quantity":2}`
	req := httptest.NewRequest(http.MethodPost, reservationsURL, strings.NewReader(body))

	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusCreated)
	}

	var res struct {
		Data  reservation.Reservation `json:"data"`
		Error *response.Error         `json:"error"`
	}

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
	}

	if res.Error != nil {
		t.Errorf("error = %v, want nil; body = %s", res.Error, w.Body.String())
	}

	if res.Data.CustomerName != "budi" {
		t.Errorf("customer_name = %q, want = %q", res.Data.CustomerName, "budi")
	}

	if res.Data.ID != 1 {
		t.Errorf("id = %d, want = %d", res.Data.ID, 1)
	}
}
