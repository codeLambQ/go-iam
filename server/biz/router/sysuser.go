package router

import (
	"go-iam/server/internal/base"
	"go-iam/server/internal/custom/c_result"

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

	c_result.Result(ctx, base.ResultSuccessMsg("user pong"))

}
