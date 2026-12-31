package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	metorial "github.com/metorial/metorial-go/v1"
)

// Error is an answer of the API that isn't a success.
type Error struct {
	Status      int          `json:"-"`
	RequestID   string       `json:"-"`
	Code        string       `json:"code"`
	Message     string       `json:"message"`
	Hint        string       `json:"hint"`
	Description string       `json:"description"`
	Fields      []FieldError `json:"errors"`
}

type FieldError struct {
	Path    []any  `json:"path"`
	Message string `json:"message"`
}

func errorOf(response *metorial.RawResponse) *Error {
	result := &Error{}
	if json.Unmarshal(response.Body, result) != nil {
		// One field of another shape shouldn't hide the message.
		var minimal struct{ Code, Message string }
		_ = json.Unmarshal(response.Body, &minimal)
		result = &Error{Code: minimal.Code, Message: minimal.Message}
	}

	result.Status = response.StatusCode
	result.RequestID = response.Headers.Get("X-Request-ID")
	if result.Message == "" {
		result.Message = http.StatusText(response.StatusCode)
	}
	return result
}

func (e *Error) Error() string {
	parts := []string{e.Message}

	switch {
	case e.Description != "":
		parts = append(parts, e.Description)
	case e.Status == http.StatusPaymentRequired:
		parts = append(parts, "The plan of this organization doesn't include this feature.")
	case e.Status == http.StatusForbidden:
		parts = append(parts,
			"Either this feature isn't turned on for the organization, or the API key isn't allowed to use it.")
	case e.Status == http.StatusUnauthorized:
		parts = append(parts, "Check `api_key` and `api_host` of the provider.")
	case e.Hint != "" && len(e.Fields) == 0:
		parts = append(parts, e.Hint)
	}

	details := fmt.Sprintf("Status %d", e.Status)
	if e.Code != "" {
		details += ", " + e.Code
	}
	if e.RequestID != "" {
		details += ", request " + e.RequestID
	}
	return strings.Join(append(parts, "("+details+")"), "\n\n")
}

// ConnectionError means that there was no usable answer, so nobody knows whether the request worked.
type ConnectionError struct {
	Host string
	err  error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("No answer from %s: %s", e.Host, e.err)
}

func (e *ConnectionError) Unwrap() error { return e.err }

func IsNotFound(err error) bool {
	var apiError *Error
	return errors.As(err, &apiError) && apiError.Status == http.StatusNotFound
}

// IsUnclear says that a write may have worked although it failed here.
func IsUnclear(err error) bool {
	var connection *ConnectionError
	var apiError *Error
	return errors.As(err, &connection) || (errors.As(err, &apiError) && apiError.Status >= 500)
}
