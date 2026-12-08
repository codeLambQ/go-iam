package middleware

import (
	clogger "go-iam/server/internal/custom/c_logger"

	"github.com/gin-gonic/gin"
)

func GinRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		logger := clogger.GetLogger(c)
		handlerFunc := gin.RecoveryWithWriter(logger)
		handlerFunc(c)
	}
}
