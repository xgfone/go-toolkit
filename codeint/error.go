// Copyright 2025~2026 xgfone
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package codeint provides an error based on the integer code.
package codeint

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/xgfone/go-toolkit/internal/pools"
)

var _ error = Error{}

// Error is used to stand for an error based the integer code.
//
// Error values are not comparable. Use [errors.Is] to match error codes.
type Error struct {
	// Prevent [errors.Is] from comparing interface fields before calling [Error.Is].
	_ [0]func()

	Data    any    `json:",omitzero"`
	Code    int    `json:",omitzero"`
	Reason  string `json:",omitzero"`
	Message string `json:",omitzero"`

	Err error `json:"-"`

	// Status overrides the HTTP response status without changing Code.
	// When Status is zero, [Error.StatusCode] uses Code if it is in [100, 599],
	// or 500 otherwise. JSON encoding and decoding ignore Status.
	Status int `json:"-"`
}

// NewError returns a new [Error] with the code.
func NewError(code int) Error {
	return Error{Code: code}.WithStatus(code)
}

// String implements the interface [fmt.Stringer].
func (e Error) String() string {
	pool, buf := pools.GetBuffer(256)
	defer pools.PutBuffer(pool, buf)

	_, _ = fmt.Fprintf(buf, "code=%d", e.Code)

	if e.Message != "" {
		_, _ = fmt.Fprintf(buf, ", msg=%s", e.Message)
	}
	if e.Reason != "" {
		_, _ = fmt.Fprintf(buf, ", reason=%s", e.Reason)
	}
	if e.Data != nil {
		_, _ = fmt.Fprintf(buf, ", data=%v", e.Data)
	}

	return buf.String()
}

// Error implements the interface error.
func (e Error) Error() string {
	switch {
	case e.Err != nil:
		return e.Err.Error()

	case e.Reason != "":
		return e.Reason

	case e.Message != "":
		return e.Message

	default:
		if e.Status > 0 {
			return fmt.Sprintf("status=%d, code=%d", e.Status, e.Code)
		}
		return fmt.Sprintf("code=%d", e.Code)
	}
}

// Is reports whether e matches the target.
// A nil [*Error] target does not match.
func (e Error) Is(target error) bool {
	switch err := target.(type) {
	case Error:
		return e.Code == err.Code

	case *Error:
		return err != nil && e.Code == err.Code

	case interface{ GetCode() int }:
		return e.Code == err.GetCode()

	default:
		return errors.Is(e.Err, target)
	}
}

// Unwrap returns the wrapped error.
func (e Error) Unwrap() error {
	return e.Err
}

// GetCode returns the internal error code.
func (e Error) GetCode() int {
	return e.Code
}

// WithData returns a new [Error] with the data.
func (e Error) WithData(data any) Error {
	e.Data = data
	return e
}

// WithCode returns a new code with the status.
func (e Error) WithCode(code int) Error {
	e.Code = code
	return e
}

// WithStatus returns a new [Error] with the status.
//
// Zero clears the explicit status; other values outside [100, 599] use 500.
func (e Error) WithStatus(status int) Error {
	if status == 0 || (100 <= status && status < 600) {
		e.Status = status
	} else {
		e.Status = 500
	}

	if e.Message == "" {
		e.Message = http.StatusText(status)
	}

	return e
}

// WithError returns a new [Error] with the error.
//
// If err is nil, it will clear [Error.Reason] and [Error.Err] to ZERO.
func (e Error) WithError(err error) Error {
	if err == nil {
		e.Reason = ""
		e.Err = nil
	} else {
		e.Reason = err.Error()
		e.Err = err
	}
	return e
}

// WithErrorf returns a new [Error] with the error formatted by [fmt.Errorf].
func (e Error) WithErrorf(format string, args ...any) Error {
	return e.WithError(fmt.Errorf(format, args...))
}

// WithReason returns a new [Error] with the reason.
func (e Error) WithReason(reason string) Error {
	e.Reason = reason
	return e
}

// WithReasonf returns a new [Error] with the reason formatted by [fmt.Sprintf].
func (e Error) WithReasonf(format string, args ...any) Error {
	return e.WithReason(fmt.Sprintf(format, args...))
}

// WithMessage returns a new [Error] with the message.
func (e Error) WithMessage(msg string) Error {
	e.Message = msg
	return e
}

// WithMessagef returns a new [Error] with the message formatted by [fmt.Sprintf].
func (e Error) WithMessagef(msg string, args ...any) Error {
	return e.WithMessage(fmt.Sprintf(msg, args...))
}

// Wrap converts err into an error suitable for returning from a function.
//
// It returns nil if err is nil, preserves err if it is already an [Error] or
// [*Error], converts err if it implements interface{ ToError() error }, and
// otherwise returns a copy of e wrapping err.
func (e Error) Wrap(err error) error {
	switch _err := err.(type) {
	case nil:
		return nil

	case Error:
		return err

	case *Error:
		if _err == nil {
			return nil
		}
		return err

	case interface{ ToError() error }:
		return _err.ToError()

	default:
		return e.WithError(err)
	}
}
