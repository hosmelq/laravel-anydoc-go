package anydoc

import (
	"errors"
	"fmt"
	"net/http"
)

// TooLargeError reports a document larger than ANYDOC_MAX_FILE_SIZE. A
// handler that returns it answers 413.
type TooLargeError struct {
	// Limit is the largest document to convert, in bytes.
	Limit int64
}

func (e *TooLargeError) Error() string {
	return fmt.Sprintf("anydoc: the document is larger than the limit of %d bytes", e.Limit)
}

// StatusCode returns 413, the status a handler that returns e answers with.
func (e *TooLargeError) StatusCode() int {
	return http.StatusRequestEntityTooLarge
}

// statusError gives an error of the core library, which knows nothing about
// HTTP, the status a handler that returns it answers with.
type statusError struct {
	error

	status int
}

// StatusCode returns the status a handler that returns e answers with.
func (e *statusError) StatusCode() int {
	return e.status
}

func (e *statusError) Unwrap() error {
	return e.error
}

// withStatus gives err its status: 422 for a [ConvertError] and 502 for an
// [OCRError]. Other errors pass through unchanged.
func withStatus(err error) error {
	if _, ok := errors.AsType[*ConvertError](err); ok {
		return &statusError{error: err, status: http.StatusUnprocessableEntity}
	}

	if _, ok := errors.AsType[*OCRError](err); ok {
		return &statusError{error: err, status: http.StatusBadGateway}
	}

	return err
}
