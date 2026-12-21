package stytcherror

import (
	"errors"
	"fmt"
	"strings"
)

type Error struct {
	StatusCode   int     `json:"status_code,omitempty"`
	RequestID    string  `json:"request_id,omitempty"`
	ErrorType    Type    `json:"error_type,omitempty"`
	ErrorMessage Message `json:"error_message,omitempty"`
	ErrorURL     URL     `json:"error_url,omitempty"`
}

type (
	Type    string
	Message string
	URL     string
)

func (e Error) Error() string {
	var es strings.Builder
	es.WriteString("Stytch Error - ")

	if e.RequestID != "" {
		fmt.Fprintf(&es, "request ID: %s, ", e.RequestID)
	}

	fmt.Fprintf(&es, "status code: %d, type: %s, message: %s",
		e.StatusCode, e.ErrorType, e.ErrorMessage)

	if e.ErrorURL != "" {
		fmt.Fprintf(&es, " error_url: %s", e.ErrorURL)
	}
	return es.String()
}

var ErrInvalidRequestPath = errors.New("invalid request path")
