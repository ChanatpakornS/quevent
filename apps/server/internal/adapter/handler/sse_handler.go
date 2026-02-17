package handler

import (
	"bufio"
	"encoding/json"
	"fmt"
	"time"

	"quevent/internal/common/logger"
	"quevent/internal/core/domain"
	"quevent/internal/core/port"

	"github.com/gofiber/fiber/v3"
)

type SSEHandler struct {
	service port.QueueService
}

func NewSSEHandler(service port.QueueService) *SSEHandler {
	return &SSEHandler{service: service}
}

func (h *SSEHandler) Stream(c fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Access-Control-Allow-Origin", "*")

	c.RequestCtx().SetBodyStreamWriter(func(w *bufio.Writer) {
		events := make(chan domain.QueueEvent, 64)
		done := make(chan struct{})
		defer close(done)

		if err := h.service.Subscribe(done, events); err != nil {
			logger.Error("sse subscribe failed", "error", err)
			return
		}

		logger.Info("sse client connected")
		defer logger.Info("sse client disconnected")

		writeSSE := func(eventType string, data []byte) error {
			if _, err := fmt.Fprintf(w, "event: %s\n", eventType); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
				return err
			}
			return w.Flush()
		}

		connPayload, _ := json.Marshal(map[string]string{
			"status": "connected",
		})
		if err := writeSSE("connected", connPayload); err != nil {
			logger.Error("sse initial write failed", "error", err)
			return
		}

		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case event, ok := <-events:
				if !ok {
					return
				}

				data, err := json.Marshal(event)
				if err != nil {
					logger.Error("sse marshal event failed", "error", err)
					continue
				}

				if err := writeSSE(event.Type, data); err != nil {
					logger.Error("sse write failed", "error", err)
					return
				}
			case <-ticker.C:
				keepalive, _ := json.Marshal(map[string]int64{
					"ts": time.Now().Unix(),
				})
				if err := writeSSE("keepalive", keepalive); err != nil {
					logger.Error("sse keepalive failed", "error", err)
					return
				}
			}
		}
	})

	return nil
}

func (h *SSEHandler) Register(app *fiber.App) {
	app.Get("/api/v1/queue/events", h.Stream)
}
