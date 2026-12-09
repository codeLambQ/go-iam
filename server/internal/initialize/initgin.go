package initialize

import (
	"fmt"
	"go-iam/server/biz/router"
	"go-iam/server/biz/router/middleware"
	"go-iam/server/internal/configs"

	"github.com/gin-gonic/gin"
)

func initGin() error {
	server := configs.GetConfig().Server
	gin.SetMode(server.Env)
	engine := gin.New()
	engine.Use(middleware.GinLogger)
	engine.Use(middleware.GinRecovery())
	rg := engine.Group("/api")
	router.InitRouter(rg)

	port := server.Port
	engine.Run(fmt.Sprintf(":%d", port))
	return nil
}
