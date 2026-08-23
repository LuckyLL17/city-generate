package handler

import (
	"errors"
	"strings"

	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证接口
type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Register POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Nickname string `json:"nickname"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, errors.New("请求参数无效"))
		return
	}
	u, err := h.auth.Register(strings.TrimSpace(req.Username), req.Password, req.Nickname)
	if err != nil {
		fail(c, err)
		return
	}
	okMsg(c, "注册成功", gin.H{"id": u.ID, "username": u.Username, "nickname": u.Nickname})
}

// Login POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, errors.New("请求参数无效"))
		return
	}
	token, u, err := h.auth.Login(strings.TrimSpace(req.Username), req.Password)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{
		"token":    token,
		"id":       u.ID,
		"username": u.Username,
		"nickname": u.Nickname,
	})
}

// Profile GET /api/v1/auth/me
func (h *AuthHandler) Profile(c *gin.Context) {
	uid := c.GetUint("uid")
	name := c.GetString("uname")
	ok(c, gin.H{"id": uid, "username": name})
}
