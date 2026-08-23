package handler

import (
	"errors"

	"city-generator/internal/repository"
	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// ok 返回成功响应
func ok(c *gin.Context, data any) {
	c.JSON(200, gin.H{"code": 0, "data": data})
}

// okMsg 返回带消息的成功响应
func okMsg(c *gin.Context, msg string, data any) {
	c.JSON(200, gin.H{"code": 0, "msg": msg, "data": data})
}

// fail 返回失败响应，按错误类型选择 HTTP 状态码
func fail(c *gin.Context, err error) {
	code := 400
	msg := err.Error()
	switch extractErrKind(err) {
	case errNotFound:
		code = 404
	case errForbidden:
		code = 403
	case errUnauthorized:
		code = 401
	}
	c.JSON(code, gin.H{"code": -1, "msg": msg})
}

type errKind int

const (
	errNormal errKind = iota
	errNotFound
	errForbidden
	errUnauthorized
)

func extractErrKind(err error) errKind {
	switch {
	case errors.Is(err, repository.ErrCityNotFound),
		errors.Is(err, repository.ErrUserNotFound),
		errors.Is(err, repository.ErrDetailNotFound):
		return errNotFound
	case errors.Is(err, repository.ErrForbidden):
		return errForbidden
	case errors.Is(err, service.ErrInvalidCredentials):
		return errUnauthorized
	}
	return errNormal
}
