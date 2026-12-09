package c_result

import (
	"go-iam/server/internal/base"

	"github.com/gin-gonic/gin"

	"net/http"
)

// Result 返回通用的 base.Result
func Result(c *gin.Context, res *base.Result) {
	c.AbortWithStatusJSON(http.StatusOK, res)
}

// Err 返回 error 信息
func Err(c *gin.Context, err error) {
	// err = c_translator.ConvertValidateErr(err)
	//c.AbortWithStatusJSON(http.StatusOK, base.ResultFailureErr(err))
	Result(c, base.ResultFailureErr(err))
}
