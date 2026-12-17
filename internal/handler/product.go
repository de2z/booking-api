package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/de2z/booking-api/core/response"
	"github.com/de2z/booking-api/internal/product"
	"github.com/de2z/booking-api/internal/respond"
	"github.com/gin-gonic/gin"
)

const CodeDuplicateSKU = "duplicate_sku"

type ProductService interface {
	Create(ctx context.Context, p product.CreateInput) (product.Product, error)
	GetByID(ctx context.Context, id int64) (product.Product, error)
	List(ctx context.Context) ([]product.Product, error)
}

type ProductHandler struct {
	svc ProductService
}

func NewProductHandler(svc ProductService) *ProductHandler {
	return &ProductHandler{
		svc: svc,
	}
}

func writeProductError(c *gin.Context, err error) {
	if errors.Is(err, product.ErrNotFound) {
		respond.Error(c, http.StatusNotFound, response.CodeNotFound, "product not found")
	} else if errors.Is(err, product.ErrInvalidInput) {
		respond.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
	} else if errors.Is(err, product.ErrDuplicateSKU) {
		respond.Error(c, http.StatusConflict, CodeDuplicateSKU, "sku already exists")
	} else {
		respond.Error(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		slog.ErrorContext(c.Request.Context(), "product request failed", "error", err)
	}
}

// Create godoc
//
//	@Summary	Create a product
//	@Tags		products
//	@Accept		json
//	@Produce	json
//	@Param		body		body		product.CreateInput	true	"Product to create"
//	@Success	201			{object}	response.Body{data=product.Product}
//	@Failure	400			{object}	response.Body{error=response.Error}	"invalid body or validation error"
//	@Failure	409			{object}	response.Body{error=response.Error}	"duplicate sku"
//	@Failure	500			{object}	response.Body{error=response.Error}
//	@Router		/products	[post]
func (h *ProductHandler) Create(c *gin.Context) {
	var in product.CreateInput

	err := c.ShouldBindJSON(&in)

	if err != nil {
		respond.Error(c, http.StatusBadRequest, response.CodeBadRequest, "invalid JSON body")
		return
	}

	created, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		writeProductError(c, err)
		return
	}

	respond.OK(c, http.StatusCreated, created)
}

// GetByID godoc
//
//	@Summary	Get a product
//	@Tags		products
//	@Produce	json
//	@Param		id				path		int	true	"Product ID"
//	@Success	200				{object}	response.Body{data=product.Product}
//	@Failure	400				{object}	response.Body{error=response.Error}	"invalid product id"
//	@Failure	404				{object}	response.Body{error=response.Error}	"product not found"
//	@Failure	500				{object}	response.Body{error=response.Error}
//	@Router		/products/{id}	[get]
func (h *ProductHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		respond.Error(c, http.StatusBadRequest, response.CodeBadRequest, "invalid product id")
		return
	}

	p, err := h.svc.GetByID(c.Request.Context(), id)

	if err != nil {
		writeProductError(c, err)
		return
	}

	respond.OK(c, http.StatusOK, p)
}

// List godoc
//
//	@Summary	List products
//	@Tags		products
//	@Produce	json
//	@Success	200			{object}	response.Body{data=[]product.Product}
//	@Failure	500			{object}	response.Body{error=response.Error}
//	@Router		/products	[get]
func (h *ProductHandler) List(c *gin.Context) {
	p, err := h.svc.List(c.Request.Context())

	if err != nil {
		writeProductError(c, err)
		return
	}

	respond.OK(c, http.StatusOK, p)
}
