package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func init() {
	initRouterGroup = append(initRouterGroup, func(rg *gin.RouterGroup) {
		userGroup := rg.Group("user")
		userGroup.GET("/ping", _sysUser.pong)
	})
}

var _sysUser sysUser

type sysUser struct{}

func (sysUser) pong(ctx *gin.Context) {

	ctx.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "user pong",
	})

}
