package initialize

import (
	"fmt"
	"go-iam/server/biz/router/middleware"
	"go-iam/server/internal/configs"
	"net/http"

	"github.com/gin-gonic/gin"
)

func initGin() error {
	server := configs.GetConfig().Server
	gin.SetMode(server.Env)
	engine := gin.New()
	engine.Use(middleware.GinLogger)
	engine.Use(middleware.GinRecovery())

	engine.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "pong",
		})
	})
	port := server.Port
	engine.Run(fmt.Sprintf(":%d", port))
	return nil
}
