package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"eventbooking/internal/apperr"
	"eventbooking/internal/model"
)

// One error format everywhere: {"error":{"code":"...","message":"..."}}
type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type errorBody struct {
	Error errorDetail `json:"error"`
}

func sendError(c *gin.Context, status int, code, msg string) {
	c.JSON(status, errorBody{Error: errorDetail{Code: code, Message: msg}})
}

// writeError is the ONE place where domain errors become HTTP responses.
func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperr.ErrValidation):
		sendError(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, apperr.ErrNotFound):
		sendError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, apperr.ErrDuplicate):
		sendError(c, http.StatusConflict, "DUPLICATE", err.Error())
	case errors.Is(err, apperr.ErrConflict):
		sendError(c, http.StatusConflict, "CONFLICT", err.Error())
	default:
		// Log the real cause, never show SQL/internal details to the client.
		log.Printf("internal error: %v", err)
		sendError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong on our side")
	}
}

// NoRoute and NoMethod keep unknown URLs in the same JSON error format.
func NoRoute(c *gin.Context) {
	sendError(c, http.StatusNotFound, "NOT_FOUND", "route not found")
}
func NoMethod(c *gin.Context) {
	sendError(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed on this route")
}

// bindJSON reads the body into dst. On failure it writes the 400 itself and returns false.
func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		writeError(c, bindError(err))
		return false
	}
	return true
}

// bindError turns Gin/JSON/validator errors into friendly validation errors.
func bindError(err error) error {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var valErrs validator.ValidationErrors

	switch {
	case errors.Is(err, io.EOF):
		return apperr.Validation("request body is empty")
	case errors.Is(err, io.ErrUnexpectedEOF), errors.As(err, &syntaxErr):
		return apperr.Validation("malformed JSON in request body")
	case errors.As(err, &typeErr):
		return apperr.Validation("field '%s' must be of type %s", typeErr.Field, typeErr.Type)
	case errors.As(err, &valErrs):
		msgs := make([]string, 0, len(valErrs))
		for _, fe := range valErrs {
			msgs = append(msgs, fieldMessage(fe))
		}
		return apperr.Validation("%s", strings.Join(msgs, "; "))
	default:
		return apperr.Validation("invalid request body")
	}
}

func fieldMessage(fe validator.FieldError) string {
	name := toSnake(fe.Field())
	switch fe.Tag() {
	case "required":
		return name + " is required"
	case "email":
		return name + " must be a valid email address"
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", name, fe.Param())
	case "gte":
		return fmt.Sprintf("%s must be at least %s", name, fe.Param())
	case "min":
		return fmt.Sprintf("%s must be at least %s", name, fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s", name, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", name, fe.Param())
	default:
		return name + " is invalid"
	}
}

// toSnake: MaxCapacity -> max_capacity (matches our JSON names).
func toSnake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// parseID reads :id from the URL and rejects anything that is not a positive integer.
func parseID(c *gin.Context) (int, error) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return 0, apperr.Validation("id must be a positive integer")
	}
	return id, nil
}

// parseOptionalInt reads an optional positive integer query parameter (0 if absent).
func parseOptionalInt(c *gin.Context, key string) (int, error) {
	v := c.Query(key)
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, apperr.Validation("%s must be a positive integer", key)
	}
	return n, nil
}

// validationErr builds a 400 error from a fixed message.
func validationErr(msg string) error {
	return apperr.Validation("%s", msg)
}

// validEventStatus reports whether s is one of the allowed event statuses.
func validEventStatus(s string) bool {
	switch s {
	case "upcoming", "ongoing", "completed", "cancelled":
		return true
	}
	return false
}

// parsePagination reads ?page= and ?limit= (defaults 1 and 10, limit max 100).
func parsePagination(c *gin.Context) (model.PageParams, error) {
	p := model.PageParams{Page: 1, Limit: 10}
	if v := c.Query("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return p, apperr.Validation("page must be a positive integer")
		}
		p.Page = n
	}
	if v := c.Query("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			return p, apperr.Validation("limit must be between 1 and 100")
		}
		p.Limit = n
	}
	return p, nil
}
