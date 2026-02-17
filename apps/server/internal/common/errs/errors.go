package errs

import "fmt"

type Code string

const (
	CodeInternal         Code = "INTERNAL_ERROR"
	CodeValidation       Code = "VALIDATION_ERROR"
	CodeNotFound         Code = "NOT_FOUND"
	CodeQueuePublish     Code = "QUEUE_PUBLISH_FAILED"
	CodeQueueConsume     Code = "QUEUE_CONSUME_FAILED"
	CodeQueueConnect     Code = "QUEUE_CONNECTION_FAILED"
	CodeSSEStream        Code = "SSE_STREAM_FAILED"
	CodeInvalidPayload   Code = "INVALID_PAYLOAD"
	CodeMessageNotFound  Code = "MESSAGE_NOT_FOUND"
	CodeChannelClosed    Code = "CHANNEL_CLOSED"
	CodeConnectionClosed Code = "CONNECTION_CLOSED"

	// Reservation error codes
	CodeReservationNotFound  Code = "RESERVATION_NOT_FOUND"
	CodeAlreadyInQueue       Code = "ALREADY_IN_QUEUE"
	CodeProductNotFound      Code = "PRODUCT_NOT_FOUND"
	CodeProductOutOfStock    Code = "PRODUCT_OUT_OF_STOCK"
	CodeReservationNotReady  Code = "RESERVATION_NOT_READY"
	CodeReservationExpired   Code = "RESERVATION_EXPIRED"
	CodeSessionRequired      Code = "SESSION_REQUIRED"
	CodeSessionMismatch      Code = "SESSION_MISMATCH"
	CodeQueueFull            Code = "QUEUE_FULL"
	CodeReservationCancelled Code = "RESERVATION_CANCELLED"
)

var messages = map[Code]string{
	CodeInternal:         "an internal error occurred",
	CodeValidation:       "validation failed",
	CodeNotFound:         "resource not found",
	CodeQueuePublish:     "failed to publish message to queue",
	CodeQueueConsume:     "failed to consume message from queue",
	CodeQueueConnect:     "failed to connect to message broker",
	CodeSSEStream:        "failed to establish SSE stream",
	CodeInvalidPayload:   "invalid message payload",
	CodeMessageNotFound:  "message not found",
	CodeChannelClosed:    "message broker channel is closed",
	CodeConnectionClosed: "message broker connection is closed",

	// Reservation error messages
	CodeReservationNotFound:  "reservation not found",
	CodeAlreadyInQueue:       "session already has an active reservation in this queue",
	CodeProductNotFound:      "product not found",
	CodeProductOutOfStock:    "product is out of stock",
	CodeReservationNotReady:  "reservation is not ready for purchase",
	CodeReservationExpired:   "reservation has expired",
	CodeSessionRequired:      "session id is required",
	CodeSessionMismatch:      "session id does not match the reservation",
	CodeQueueFull:            "the queue is currently full",
	CodeReservationCancelled: "reservation has been cancelled",
}

type AppError struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code Code) *AppError {
	return &AppError{
		Code:    code,
		Message: messages[code],
	}
}

func Wrap(code Code, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: messages[code],
		Err:     err,
	}
}

func WithMessage(code Code, msg string) *AppError {
	return &AppError{
		Code:    code,
		Message: msg,
	}
}
