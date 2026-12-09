package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func init() {
	initRouterGroup = append(initRouterGroup, func(rg *gin.RouterGroup) {
		roleGroup := rg.Group("role")
		roleGroup.GET("/ping", _sysRole.pong)
	})
}

var _sysRole sysRole

type sysRole struct {
}

func (sysRole) pong(ctx *gin.Context) {

	ctx.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "role pong",
	})

}
