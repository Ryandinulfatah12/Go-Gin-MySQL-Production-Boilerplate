package response

import "github.com/gin-gonic/gin"

type Body struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
	Meta      any    `json:"meta,omitempty"`
	Errors    any    `json:"errors,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

func OK(c *gin.Context, status int, message string, data any, meta any) {
	c.JSON(status, Body{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func Error(c *gin.Context, status int, message string, errors any) {
	requestID, _ := c.Get("request_id")
	body := Body{
		Success: false,
		Message: message,
		Errors:  errors,
	}
	if value, ok := requestID.(string); ok {
		body.RequestID = value
	}
	c.JSON(status, body)
}
