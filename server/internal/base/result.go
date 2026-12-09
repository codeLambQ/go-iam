package base

import (
	"fmt"
	"net/http"
)

/*
{
  "code": 200/400,
  "message": "消息的结果",
  "data" {}/ []
}
*/

type Result struct {
	Code    int    `json:"code,omitempty"`    //0
	Message string `json:"message,omitempty"` // ""
	Data    any    `json:"data,omitempty"`    // nil
}

/*
1.返回成功，返回结果里需要携带data数据，可能需要message
2.返回成功，返回结构里不用携带data数据，可能需要message
3.返回失败，返回结果里需要携带data数据，可能需要message
4.返回失败，返回结构里不用携带data数据，可能需要message
5.返回失败，根据err填充message
*/

func ResultSuccess(data any, msg ...string) *Result {
	return ResultCustom(http.StatusOK, data, msg...)
}
func ResultSuccessMsg(msg ...string) *Result {
	return ResultCustom(http.StatusOK, nil, msg...)
}

func ResultFailure(data any, msg ...string) *Result {
	return ResultCustom(http.StatusBadRequest, data, msg...)
}

func ResultFailureMsg(msg ...string) *Result {
	return ResultCustom(http.StatusBadRequest, nil, msg...)

}

func ResultFailureErr(err error) *Result {
	return ResultCustom(http.StatusBadRequest, nil, err.Error())
}

func ResultCustom(code int, data any, msg ...string) *Result {
	res := Result{}
	res.Code = code
	res.Data = data
	if len(msg) <= 0 {
		if code == http.StatusOK {
			res.Message = "操作成功"
		} else {
			res.Message = "操作失败"
		}
	} else if len(msg) == 1 {
		res.Message = msg[0]
	} else {
		res.Message = fmt.Sprintf(msg[0], msg[1:])
	}

	return &res
}

// IsSuccess 判断是否成功
func (r Result) IsSuccess() bool {
	return r.Code == http.StatusOK
}

// func ResultPage(data any, page IPagination, count int64) *Result {
// 	p := Page{
// 		TotalCount: count,
// 		PageNo:     page.GetPageIndex(),
// 		PageSize:   page.GetPageSize(),
// 		Data:       data,
// 	}
// 	if count > 0 {
// 		p.TotalPages = int(p.TotalCount) / p.PageSize
// 		i := p.TotalPages % p.PageSize
// 		if i != 0 {
// 			p.TotalPages += 1
// 		}
// 	}
// 	return ResultSuccess(p, "查询成功")
// }
