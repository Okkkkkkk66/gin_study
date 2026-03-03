package res

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func response(c *gin.Context, code int, msg string, data any) {
	c.JSON(http.StatusOK, Response{
		Code: code,
		Msg:  msg,
		Data: data,
	})
}

func OK(data any, msg string, c *gin.Context) {
	response(c, http.StatusOK, msg, data)
}

func OKWithMsg(msg string, c *gin.Context) {
	OK(gin.H{}, msg, c)
}

func OKWithData(data any, c *gin.Context) {
	OK(data, "success", c)
}

func Fail(c *gin.Context, code int, msg string, data any) {
	response(c, code, msg, data)
}

func FailWithMsg(msg string, c *gin.Context) {
	Fail(c, http.StatusInternalServerError, msg, nil)
}

func FailWithData(data any, c *gin.Context) {
	Fail(c, http.StatusInternalServerError, "fail", data)
}
