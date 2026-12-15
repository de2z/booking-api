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
	"github.com/de2z/booking-api/internal/product"
	"github.com/gin-gonic/gin"
)

type fakeProductService struct {
	product  product.Product
	products []product.Product
	err      error
}

func (f *fakeProductService) Create(ctx context.Context, in product.CreateInput) (product.Product, error) {
	return f.product, f.err
}

func (f *fakeProductService) GetByID(ctx context.Context, id int64) (product.Product, error) {
	return f.product, f.err
}

func (f *fakeProductService) List(ctx context.Context) ([]product.Product, error) {
	return f.products, f.err
}

func newProductRouter(svc ProductService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewProductHandler(svc)
	r := gin.New()
	r.POST("/products", h.Create)
	r.GET("/products", h.List)
	r.GET("/products/:id", h.GetByID)
	return r
}

func TestProductHandler_Create_DuplicateSKU(t *testing.T) {
	svc := &fakeProductService{err: product.ErrDuplicateSKU}
	r := newProductRouter(svc)

	body := `{"sku":"sku-1","name":"indomie","price":3500,"stock":100}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))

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

	if res.Error.Code != CodeDuplicateSKU {
		t.Errorf("error code = %q, want = %q", res.Error.Code, CodeDuplicateSKU)
	}
}

func TestProductHandler_Create_Valid(t *testing.T) {
	svc := &fakeProductService{product: product.Product{
		ID:    1,
		SKU:   "sku-1",
		Name:  "indomie",
		Price: 3500,
		Stock: 100,
	}}

	r := newProductRouter(svc)

	body := `{"sku":"sku-1","name":"indomie","price":3500,"stock":100}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))

	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusCreated)
	}

	var res struct {
		Data  product.Product `json:"data"`
		Error *response.Error `json:"error"`
	}

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
	}

	if res.Error != nil {
		t.Errorf("error = %v, want nil; body = %s", res.Error, w.Body.String())
	}

	if res.Data.SKU != "sku-1" {
		t.Errorf("sku = %q, want = %q", res.Data.SKU, "sku-1")
	}

	if res.Data.ID != 1 {
		t.Errorf("id = %d, want = %d", res.Data.ID, 1)
	}

}

func TestProductHandler_Create_InvalidJson(t *testing.T) {
	svc := &fakeProductService{}

	r := newProductRouter(svc)

	body := `{"sku":`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))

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

func TestProductHandler_Create_InvalidRequest(t *testing.T) {
	svc := &fakeProductService{err: fmt.Errorf("%w: sku is required", product.ErrInvalidInput)}

	r := newProductRouter(svc)

	body := `{"sku":"sku-1","name":"indomie","price":3500,"stock":100}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))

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

	if !strings.Contains(res.Error.Message, "sku is required") {
		t.Errorf("errorMsg = %s, want contains = %s", res.Error.Message, "sku is required")
	}
}

func TestProductHandler_Create_InternalError(t *testing.T) {
	secret := "db exploded"
	svc := &fakeProductService{err: errors.New(secret)}

	r := newProductRouter(svc)

	body := `{"sku":"sku-1","name":"indomie","price":3500,"stock":100}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))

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

	if strings.Contains(w.Body.String(), secret) {
		t.Errorf("internal error leaked to client: %q", w.Body.String())
	}
}

func TestProductHandler_Get_InvalidID(t *testing.T) {
	svc := &fakeProductService{}

	r := newProductRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/products/abc", nil)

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

func TestProductHandler_Get_NotFound(t *testing.T) {
	svc := &fakeProductService{err: product.ErrNotFound}

	r := newProductRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)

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
}

func TestProductHandler_Get_Valid(t *testing.T) {
	svc := &fakeProductService{product: product.Product{ID: 1}}

	r := newProductRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)

	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusOK)
	}

	var res struct {
		Data  product.Product `json:"data"`
		Error *response.Error `json:"error"`
	}

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
	}

	if res.Error != nil {
		t.Errorf("error = %v, want nil; body = %s", res.Error, w.Body.String())
	}

	if res.Data.ID != 1 {
		t.Errorf("id = %d, want = %d", res.Data.ID, 1)
	}
}

func TestProductHandler_List_Valid(t *testing.T) {
	svc := &fakeProductService{products: []product.Product{{ID: 1}, {ID: 2}}}

	r := newProductRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/products", nil)

	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = %d", w.Code, http.StatusOK)
	}

	var res struct {
		Data  []product.Product `json:"data"`
		Error *response.Error   `json:"error"`
	}

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %s", err, w.Body.String())
	}

	if res.Error != nil {
		t.Errorf("error = %v, want nil; body = %s", res.Error, w.Body.String())
	}

	if len(res.Data) != 2 {
		t.Errorf("len data = %d, want = %d", len(res.Data), 2)
	}
}
