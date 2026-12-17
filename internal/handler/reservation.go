package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/de2z/booking-api/core/response"
	"github.com/de2z/booking-api/internal/reservation"
	"github.com/de2z/booking-api/internal/respond"
	"github.com/gin-gonic/gin"
)

type ReservationService interface {
	Create(ctx context.Context, in reservation.CreateInput) (reservation.Reservation, error)
	Pickup(ctx context.Context, id int64) (reservation.Reservation, error)
	Cancel(ctx context.Context, id int64) (reservation.Reservation, error)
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
const CodeInvalidState = "invalid_state"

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
	} else if errors.Is(err, reservation.ErrInvalidState) {
		respond.Error(c, http.StatusConflict, CodeInvalidState, "reservation is not pending")
		return
	} else if errors.Is(err, reservation.ErrNotFound) {
		respond.Error(c, http.StatusNotFound, response.CodeNotFound, "reservation not found")
		return
	} else {
		respond.Error(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		slog.ErrorContext(c.Request.Context(), "reservation request failed", "error", err)
		return
	}
}

// Create godoc
//
//	@Summary	Create a reservation
//	@Tags		reservations
//	@Accept		json
//	@Produce	json
//	@Param		body			body		reservation.CreateInput	true	"Reservation to create"
//	@Success	201				{object}	response.Body{data=reservation.Reservation}
//	@Failure	400				{object}	response.Body{error=response.Error}	"invalid body or validation error"
//	@Failure	404				{object}	response.Body{error=response.Error}	"product not found"
//	@Failure	409				{object}	response.Body{error=response.Error}	"insufficient stock"
//	@Failure	500				{object}	response.Body{error=response.Error}
//	@Router		/reservations	[post]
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

// Pickup godoc
//
//	@Summary	Pickup a reservation
//	@Tags		reservations
//	@Produce	json
//	@Param		id							path		int	true	"Reservation ID"
//	@Success	200							{object}	response.Body{data=reservation.Reservation}
//	@Failure	400							{object}	response.Body{error=response.Error}	"invalid reservation ID"
//	@Failure	404							{object}	response.Body{error=response.Error}	"reservation not found"
//	@Failure	409							{object}	response.Body{error=response.Error}	"invalid state"
//	@Failure	500							{object}	response.Body{error=response.Error}
//	@Router		/reservations/{id}/pickup	[post]
func (h *ReservationHandler) Pickup(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		respond.Error(c, http.StatusBadRequest, response.CodeBadRequest, "invalid reservation id")
		return
	}

	resv, err := h.svc.Pickup(c.Request.Context(), id)

	if err != nil {
		writeReservationError(c, err)
		return
	}

	respond.OK(c, http.StatusOK, resv)
}

// Cancel godoc
//
//	@Summary	Cancel a reservation
//	@Tags		reservations
//	@Produce	json
//	@Param		id							path		int	true	"Reservation ID"
//	@Success	200							{object}	response.Body{data=reservation.Reservation}
//	@Failure	400							{object}	response.Body{error=response.Error}	"invalid reservation ID"
//	@Failure	404							{object}	response.Body{error=response.Error}	"reservation not found"
//	@Failure	409							{object}	response.Body{error=response.Error}	"invalid state"
//	@Failure	500							{object}	response.Body{error=response.Error}
//	@Router		/reservations/{id}/cancel	[post]
func (h *ReservationHandler) Cancel(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		respond.Error(c, http.StatusBadRequest, response.CodeBadRequest, "invalid reservation id")
		return
	}

	resv, err := h.svc.Cancel(c.Request.Context(), id)

	if err != nil {
		writeReservationError(c, err)
		return
	}

	respond.OK(c, http.StatusOK, resv)
}
