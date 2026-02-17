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
