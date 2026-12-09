package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var initRouterGroup = make([]func(*gin.RouterGroup), 0)

func InitRouter(rg *gin.RouterGroup) {

	for _, f := range initRouterGroup {
		f(rg)
	}

	rg.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "pong",
		})
	})
}
