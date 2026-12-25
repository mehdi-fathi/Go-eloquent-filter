package helpers

import "net/http"

// EloquentFilterError is a filter input error. PHP used EloquentFilterException.
type EloquentFilterError struct {
	Message string
}

func (e EloquentFilterError) Error() string { return e.Message }

// StatusCode marks request mistakes as 422.
func (e EloquentFilterError) StatusCode() int { return http.StatusUnprocessableEntity }

// FilterError builds a filter input error.
func FilterError(message string) error {
	return EloquentFilterError{Message: message}
}

// RateLimitError is returned when filter rate limiting rejects a call.
type RateLimitError struct {
	Message string
}

func (e RateLimitError) Error() string { return e.Message }

func (e RateLimitError) StatusCode() int { return http.StatusTooManyRequests }
