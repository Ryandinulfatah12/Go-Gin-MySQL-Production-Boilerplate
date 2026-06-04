package middleware

import (
	stderrors "errors"
	"net/http"

	"boilerplate-gin-mysql/internal/response"
	appErrors "boilerplate-gin-mysql/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func ErrorHandler(log *zap.Logger, debug bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		err := c.Errors.Last().Err
		status, message, details := normalizeError(err, debug)
		if status >= http.StatusInternalServerError {
			log.Error("request failed",
				zap.Error(err),
				zap.String("request_id", requestID(c)),
				zap.String("method", c.Request.Method),
				zap.String("path", c.Request.URL.Path),
			)
		}

		response.Error(c, status, message, details)
	}
}

func Recovery(log *zap.Logger, debug bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Error("panic recovered",
					zap.Any("panic", recovered),
					zap.String("request_id", requestID(c)),
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
				)
				message := "internal server error"
				if debug {
					message = "panic recovered"
				}
				response.Error(c, http.StatusInternalServerError, message, nil)
				c.Abort()
			}
		}()
		c.Next()
	}
}

func normalizeError(err error, debug bool) (int, string, any) {
	var appErr *appErrors.AppError
	if stderrors.As(err, &appErr) {
		return appErr.Status, appErr.Message, appErr.Details
	}

	var validationErrors validator.ValidationErrors
	if stderrors.As(err, &validationErrors) {
		return http.StatusUnprocessableEntity, "validation failed", validationDetails(validationErrors)
	}

	if stderrors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, "resource not found", nil
	}

	if debug {
		return http.StatusInternalServerError, err.Error(), nil
	}
	return http.StatusInternalServerError, "internal server error", nil
}

func validationDetails(errs validator.ValidationErrors) []map[string]string {
	details := make([]map[string]string, 0, len(errs))
	for _, err := range errs {
		details = append(details, map[string]string{
			"field": err.Field(),
			"rule":  err.Tag(),
		})
	}
	return details
}

func requestID(c *gin.Context) string {
	value, _ := c.Get("request_id")
	if requestID, ok := value.(string); ok {
		return requestID
	}
	return ""
}
