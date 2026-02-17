package handler

import (
	"quevent/internal/common/errs"
	"quevent/internal/common/logger"
	"quevent/internal/core/domain"
	"quevent/internal/core/port"

	"github.com/gofiber/fiber/v3"
)

type QueueHandler struct {
	service port.QueueService
}

func NewQueueHandler(service port.QueueService) *QueueHandler {
	return &QueueHandler{service: service}
}

type PublishRequest struct {
	Payload string `json:"payload"`
}

type JoinQueueRequest struct {
	SessionID string `json:"session_id"`
	ProductID string `json:"product_id"`
}

type CompletePurchaseRequest struct {
	ReservationID string `json:"reservation_id"`
	SessionID     string `json:"session_id"`
}

type CancelReservationRequest struct {
	SessionID string `json:"session_id"`
}

type ErrorResponse struct {
	Code    errs.Code `json:"code"`
	Message string    `json:"message"`
}

func (h *QueueHandler) handleError(c fiber.Ctx, err error, fallbackCode errs.Code, fallbackMsg string, statusCode int) error {
	if appErr, ok := err.(*errs.AppError); ok {
		sc := statusCode
		switch appErr.Code {
		case errs.CodeReservationNotFound, errs.CodeProductNotFound, errs.CodeMessageNotFound:
			sc = fiber.StatusNotFound
		case errs.CodeAlreadyInQueue, errs.CodeProductOutOfStock, errs.CodeReservationExpired,
			errs.CodeReservationNotReady, errs.CodeReservationCancelled, errs.CodeQueueFull:
			sc = fiber.StatusConflict
		case errs.CodeSessionRequired, errs.CodeSessionMismatch, errs.CodeValidation, errs.CodeInvalidPayload:
			sc = fiber.StatusBadRequest
		}
		return c.Status(sc).JSON(ErrorResponse{
			Code:    appErr.Code,
			Message: appErr.Message,
		})
	}

	return c.Status(statusCode).JSON(ErrorResponse{
		Code:    fallbackCode,
		Message: fallbackMsg,
	})
}

// Publish handles the original message queue publish endpoint
func (h *QueueHandler) Publish(c fiber.Ctx) error {
	var req PublishRequest
	if err := c.Bind().JSON(&req); err != nil {
		logger.Error("failed to parse publish request", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeValidation,
			Message: "invalid request body",
		})
	}

	if req.Payload == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeInvalidPayload,
			Message: "payload is required",
		})
	}

	msg, err := h.service.Publish(c.Context(), req.Payload)
	if err != nil {
		logger.Error("failed to publish message", "error", err)
		return h.handleError(c, err, errs.CodeInternal, "failed to publish message", fiber.StatusInternalServerError)
	}

	return c.Status(fiber.StatusCreated).JSON(msg)
}

// JoinQueue handles a user joining the reservation queue for a product
func (h *QueueHandler) JoinQueue(c fiber.Ctx) error {
	var req JoinQueueRequest
	if err := c.Bind().JSON(&req); err != nil {
		logger.Error("failed to parse join queue request", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeValidation,
			Message: "invalid request body",
		})
	}

	if req.SessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeSessionRequired,
			Message: "session_id is required",
		})
	}

	reservation, err := h.service.JoinQueue(c.Context(), domain.JoinQueueRequest{
		SessionID: req.SessionID,
		ProductID: req.ProductID,
	})
	if err != nil {
		logger.Error("failed to join queue", "error", err, "session_id", req.SessionID)
		return h.handleError(c, err, errs.CodeInternal, "failed to join queue", fiber.StatusInternalServerError)
	}

	return c.Status(fiber.StatusCreated).JSON(reservation)
}

// GetPosition returns the current position and status for a reservation
func (h *QueueHandler) GetPosition(c fiber.Ctx) error {
	reservationID := c.Params("id")
	if reservationID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeValidation,
			Message: "reservation id is required",
		})
	}

	position, err := h.service.GetPosition(c.Context(), reservationID)
	if err != nil {
		logger.Error("failed to get position", "error", err, "reservation_id", reservationID)
		return h.handleError(c, err, errs.CodeInternal, "failed to get position", fiber.StatusInternalServerError)
	}

	return c.Status(fiber.StatusOK).JSON(position)
}

// CompletePurchase completes the purchase for a ready reservation
func (h *QueueHandler) CompletePurchase(c fiber.Ctx) error {
	reservationID := c.Params("id")
	if reservationID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeValidation,
			Message: "reservation id is required",
		})
	}

	var req CompletePurchaseRequest
	if err := c.Bind().JSON(&req); err != nil {
		logger.Error("failed to parse complete purchase request", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeValidation,
			Message: "invalid request body",
		})
	}

	if req.SessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeSessionRequired,
			Message: "session_id is required",
		})
	}

	reservation, err := h.service.CompletePurchase(c.Context(), domain.CompleteRequest{
		ReservationID: reservationID,
		SessionID:     req.SessionID,
	})
	if err != nil {
		logger.Error("failed to complete purchase", "error", err, "reservation_id", reservationID)
		return h.handleError(c, err, errs.CodeInternal, "failed to complete purchase", fiber.StatusInternalServerError)
	}

	return c.Status(fiber.StatusOK).JSON(reservation)
}

// CancelReservation cancels an active reservation
func (h *QueueHandler) CancelReservation(c fiber.Ctx) error {
	reservationID := c.Params("id")
	if reservationID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeValidation,
			Message: "reservation id is required",
		})
	}

	var req CancelReservationRequest
	if err := c.Bind().JSON(&req); err != nil {
		logger.Error("failed to parse cancel reservation request", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeValidation,
			Message: "invalid request body",
		})
	}

	if req.SessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeSessionRequired,
			Message: "session_id is required",
		})
	}

	reservation, err := h.service.CancelReservation(c.Context(), reservationID, req.SessionID)
	if err != nil {
		logger.Error("failed to cancel reservation", "error", err, "reservation_id", reservationID)
		return h.handleError(c, err, errs.CodeInternal, "failed to cancel reservation", fiber.StatusInternalServerError)
	}

	return c.Status(fiber.StatusOK).JSON(reservation)
}

// GetQueueStats returns aggregate stats for the queue of a product
func (h *QueueHandler) GetQueueStats(c fiber.Ctx) error {
	productID := c.Query("product_id", "default")

	stats, err := h.service.GetQueueStats(c.Context(), productID)
	if err != nil {
		logger.Error("failed to get queue stats", "error", err, "product_id", productID)
		return h.handleError(c, err, errs.CodeInternal, "failed to get queue stats", fiber.StatusInternalServerError)
	}

	return c.Status(fiber.StatusOK).JSON(stats)
}

// GetProduct returns product info including stock levels
func (h *QueueHandler) GetProduct(c fiber.Ctx) error {
	productID := c.Params("id", "default")

	product, err := h.service.GetProduct(c.Context(), productID)
	if err != nil {
		logger.Error("failed to get product", "error", err, "product_id", productID)
		return h.handleError(c, err, errs.CodeInternal, "failed to get product", fiber.StatusInternalServerError)
	}

	return c.Status(fiber.StatusOK).JSON(product)
}

// GetReservationBySession returns the active reservation for a session and product
func (h *QueueHandler) GetReservationBySession(c fiber.Ctx) error {
	sessionID := c.Query("session_id")
	productID := c.Query("product_id", "default")

	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Code:    errs.CodeSessionRequired,
			Message: "session_id query parameter is required",
		})
	}

	reservation, err := h.service.GetReservationBySession(c.Context(), sessionID, productID)
	if err != nil {
		logger.Error("failed to get reservation by session", "error", err, "session_id", sessionID)
		return h.handleError(c, err, errs.CodeInternal, "failed to get reservation", fiber.StatusInternalServerError)
	}

	return c.Status(fiber.StatusOK).JSON(reservation)
}

func (h *QueueHandler) Register(app *fiber.App) {
	api := app.Group("/api/v1")

	// Original message queue endpoint
	api.Post("/queue/publish", h.Publish)

	// Reservation queue endpoints
	api.Post("/queue/join", h.JoinQueue)
	api.Get("/queue/position/:id", h.GetPosition)
	api.Post("/queue/complete/:id", h.CompletePurchase)
	api.Post("/queue/cancel/:id", h.CancelReservation)
	api.Get("/queue/stats", h.GetQueueStats)
	api.Get("/queue/reservation", h.GetReservationBySession)

	// Product endpoint
	api.Get("/product/:id", h.GetProduct)
}
