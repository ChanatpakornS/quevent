package handler

import (
	"quevent/internal/common/errs"
	"quevent/internal/common/logger"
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

type ErrorResponse struct {
	Code    errs.Code `json:"code"`
	Message string    `json:"message"`
}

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

		if appErr, ok := err.(*errs.AppError); ok {
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
				Code:    appErr.Code,
				Message: appErr.Message,
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Code:    errs.CodeInternal,
			Message: "failed to publish message",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(msg)
}

func (h *QueueHandler) Register(app *fiber.App) {
	api := app.Group("/api/v1")
	api.Post("/queue/publish", h.Publish)
}
