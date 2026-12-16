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
	gotMethod   string
	gotID       int64
	reservation reservation.Reservation
	err         error
}

func (f *fakeReservationService) Create(ctx context.Context, in reservation.CreateInput) (reservation.Reservation, error) {
	return f.reservation, f.err
}

func (f *fakeReservationService) Pickup(ctx context.Context, id int64) (reservation.Reservation, error) {
	f.gotID = id
	f.gotMethod = "pickup"
	return f.reservation, f.err
}

func (f *fakeReservationService) Cancel(ctx context.Context, id int64) (reservation.Reservation, error) {
	f.gotID = id
	f.gotMethod = "cancel"
	return f.reservation, f.err
}

func newReservationRouter(svc ReservationService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewReservationHandler(svc)
	r := gin.New()
	r.POST(reservationsURL, h.Create)
	r.POST(reservationsURL+"/:id/pickup", h.Pickup)
	r.POST(reservationsURL+"/:id/cancel", h.Cancel)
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

func TestReservationHandler_Transition(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		fakeErr    error
		wantStatus int
		wantCode   string
		wantMethod string
	}{
		{"pickup ok", reservationsURL + "/7/pickup", nil, http.StatusOK, "", "pickup"},
		{"pickup invalid id", reservationsURL + "/abc/pickup", nil, http.StatusBadRequest, response.CodeBadRequest, ""},
		{"pickup not found", reservationsURL + "/7/pickup", reservation.ErrNotFound, http.StatusNotFound, response.CodeNotFound, "pickup"},
		{"pickup invalid state", reservationsURL + "/7/pickup", reservation.ErrInvalidState, http.StatusConflict, CodeInvalidState, "pickup"},
		{"pickup internal (500)", reservationsURL + "/7/pickup", errors.New("db exploded"), http.StatusInternalServerError, response.CodeInternal, "pickup"},

		{"cancel ok", reservationsURL + "/7/cancel", nil, http.StatusOK, "", "cancel"},
		{"cancel invalid id", reservationsURL + "/abc/cancel", nil, http.StatusBadRequest, response.CodeBadRequest, ""},
		{"cancel not found", reservationsURL + "/7/cancel", reservation.ErrNotFound, http.StatusNotFound, response.CodeNotFound, "cancel"},
		{"cancel invalid state", reservationsURL + "/7/cancel", reservation.ErrInvalidState, http.StatusConflict, CodeInvalidState, "cancel"},
		{"cancel internal (500)", reservationsURL + "/7/cancel", errors.New("db exploded"), http.StatusInternalServerError, response.CodeInternal, "cancel"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := &fakeReservationService{
				reservation: reservation.Reservation{ID: 7},
				err:         test.fakeErr,
			}
			r := newReservationRouter(svc)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, test.path, nil))

			if test.wantMethod == "" && svc.gotMethod != "" {
				t.Errorf("want method empty, got method = %s", svc.gotMethod)
			}

			if test.wantMethod != "" && svc.gotMethod != test.wantMethod {
				t.Errorf("wantMethod = %s, got = %s", test.wantMethod, svc.gotMethod)
			}

			if w.Code != test.wantStatus {
				t.Errorf("status = %d, want = %d", w.Code, test.wantStatus)
			}

			var res struct {
				Data  reservation.Reservation `json:"data"`
				Error *response.Error         `json:"error"`
			}

			if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
				t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
			}

			if test.wantCode == "" {
				if res.Error != nil {
					t.Fatalf("error = %v, want no error", res.Error)
				}

				if svc.gotID != 7 {
					t.Errorf("svc.gotID = %d, want = 7", svc.gotID)
				}
			} else {
				if res.Error == nil {
					t.Fatalf("error = nil, want error")
				}

				if res.Error.Code != test.wantCode {
					t.Errorf("code = %q, want = %q", res.Error.Code, test.wantCode)
				}

				if w.Code == http.StatusInternalServerError && strings.Contains(w.Body.String(), "db exploded") {
					t.Errorf("internal error leaked to client: %q", res.Error.Message)
				}
			}

		})
	}
}
