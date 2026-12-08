package middleware

import (
	clogger "go-iam/server/internal/custom/c_logger"
	"go-iam/server/internal/static"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func GinLogger(c *gin.Context) {
	c.Set(static.CtxTraceID, "gin-logger")
	start := time.Now()
	ginLogger := clogger.GetLogger(c)
	path := c.Request.URL.Path
	method := c.Request.Method
	c.Next()
	cost := time.Since(start)

	ginLogger.DebugZap("record ---> ",
		zap.Int("status", c.Writer.Status()),
		zap.String("path", path),
		zap.String("method", method),
		zap.String("cost", cost.String()),
	)
}
