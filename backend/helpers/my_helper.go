package helpers

import (
	"fmt"
	"net"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
)

func GetIPAddress(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func ToPtr[T any](v T) *T {
	return &v
}

type Response struct {
	Status     bool        `json:"status"`
	Message    string      `json:"message"`
	Token      string      `json:"token,omitempty"`
	Data       interface{} `json:"data,omitempty"`
	Errors     interface{} `json:"errors,omitempty"`
	Pagination interface{} `json:"pagination,omitempty"`
}

type ValidationError struct {
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors"`
}

func BasicResponse(status bool, message string) Response {
	return Response{
		Status:  status,
		Message: message,
	}
}

func AuthResponseToken(status bool, message, token string) Response {
	return Response{
		Status:  status,
		Message: message,
		Token:   token,
	}
}

func SuccessResponseWithData(status bool, message string, data interface{}) Response {
	return Response{
		Status:  status,
		Message: message,
		Data:    data,
	}
}

func SuccessResponseWithDataPagination(status bool, message string, data interface{}, pagination interface{}) Response {
	return Response{
		Status:     status,
		Message:    message,
		Data:       data,
		Pagination: pagination,
	}
}

func ErrorResponseRequest(status bool, message string, err interface{}) Response {
	return Response{
		Status:  status,
		Message: message,
		Errors:  err,
	}
}

func (e *ValidationError) Error() string {
	return e.Message
}

func BindAndValidate(ctx echo.Context, request interface{}) error {
	// 1. Bind dulu, bisa dari JSON atau form
	if err := ctx.Bind(request); err != nil {
		return fmt.Errorf("invalid request payload")
	}

	// 2. Handle konversi manual untuk uint64 & bool
	v := reflect.ValueOf(request).Elem()
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		formVal := ctx.FormValue(field.Tag.Get("json"))
		if formVal == "" {
			continue
		}

		switch fieldValue.Kind() {
		case reflect.Uint64:
			if parsed, err := strconv.ParseUint(formVal, 10, 64); err == nil {
				fieldValue.SetUint(parsed)
			}
		case reflect.Bool:
			if parsed, err := strconv.ParseBool(formVal); err == nil {
				fieldValue.SetBool(parsed)
			}
		}
	}

	// 3. Validate struct
	if err := ctx.Validate(request); err != nil {
		requestType := reflect.TypeOf(request).Elem()
		fieldMap := MapJSONFields(requestType)
		validationErrors := HandleValidationErrors(err, fieldMap)
		return &ValidationError{
			Message: "Bad Request",
			Errors:  validationErrors,
		}
	}

	return nil
}
