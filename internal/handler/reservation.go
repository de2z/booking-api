package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/de2z/booking-api/core/response"
	"github.com/de2z/booking-api/internal/reservation"
	"github.com/de2z/booking-api/internal/respond"
	"github.com/gin-gonic/gin"
)

type ReservationService interface {
	Create(ctx context.Context, in reservation.CreateInput) (reservation.Reservation, error)
}

type ReservationHandler struct {
	svc ReservationService
}

func NewReservationHandler(svc ReservationService) *ReservationHandler {
	return &ReservationHandler{
		svc: svc,
	}
}

const CodeInsufficientStock = "insufficient_stock"

func writeReservationError(c *gin.Context, err error) {
	if errors.Is(err, reservation.ErrInsufficientStock) {
		respond.Error(c, http.StatusConflict, CodeInsufficientStock, "insufficient stock")
		return
	} else if errors.Is(err, reservation.ErrInvalidInput) {
		respond.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
		return
	} else if errors.Is(err, reservation.ErrProductNotFound) {
		respond.Error(c, http.StatusNotFound, response.CodeNotFound, "product not found")
		return
	} else {
		respond.Error(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		slog.ErrorContext(c.Request.Context(), "reservation request failed", "error", err)
		return
	}
}

func (h *ReservationHandler) Create(c *gin.Context) {
	var in reservation.CreateInput
	err := c.ShouldBindJSON(&in)

	if err != nil {
		respond.Error(c, http.StatusBadRequest, response.CodeBadRequest, "invalid JSON body")
		return
	}

	created, err := h.svc.Create(c.Request.Context(), in)

	if err != nil {
		writeReservationError(c, err)
		return
	}

	respond.OK(c, http.StatusCreated, created)
}
