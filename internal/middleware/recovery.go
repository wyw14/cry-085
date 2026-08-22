package middleware

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func LoggedRecovery(log *zap.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, err any) {
		if log != nil {
			log.Error("panic recovered", zap.Any("error", err))
		}
		c.AbortWithStatus(500)
	})
}
