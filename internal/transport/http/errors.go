package httptransport

import "github.com/gin-gonic/gin"

type APIError struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id"`
}

func WriteError(c *gin.Context, status int, code, message string) {
	value, _ := c.Get("request_id")
	id, _ := value.(string)
	c.JSON(status, APIError{Code: code, Message: message, RequestID: id})
}
