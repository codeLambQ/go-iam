package router

import (
	"go-iam/server/internal/base"
	"go-iam/server/internal/custom/c_result"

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
	c_result.Result(ctx, base.ResultSuccessMsg("role pong"))
}
