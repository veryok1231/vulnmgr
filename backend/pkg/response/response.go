package response

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// 统一响应格式
type Resp struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

const (
	CodeOK          = 0
	CodeErr         = 1
	CodeUnauth      = 401
	CodeForbidden   = 403
	CodeNotFound    = 404
	CodeBadRequest  = 400
	CodeServerError = 500
)

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Resp{Code: CodeOK, Message: "ok", Data: data})
}

func OKMsg(c *gin.Context, msg string, data interface{}) {
	c.JSON(http.StatusOK, Resp{Code: CodeOK, Message: msg, Data: data})
}

func Fail(c *gin.Context, httpStatus, code int, msg string) {
	c.JSON(httpStatus, Resp{Code: code, Message: msg})
}

func BadRequest(c *gin.Context, msg string) {
	Fail(c, http.StatusBadRequest, CodeBadRequest, msg)
}

func Unauthorized(c *gin.Context, msg string) {
	if msg == "" {
		msg = "未登录或登录已过期"
	}
	Fail(c, http.StatusUnauthorized, CodeUnauth, msg)
}

func Forbidden(c *gin.Context, msg string) {
	if msg == "" {
		msg = "没有权限"
	}
	Fail(c, http.StatusForbidden, CodeForbidden, msg)
}

func NotFound(c *gin.Context, msg string) {
	if msg == "" {
		msg = "资源不存在"
	}
	Fail(c, http.StatusNotFound, CodeNotFound, msg)
}

func ServerError(c *gin.Context, msg string) {
	if msg == "" {
		msg = "服务器内部错误"
	}
	Fail(c, http.StatusInternalServerError, CodeServerError, msg)
}
