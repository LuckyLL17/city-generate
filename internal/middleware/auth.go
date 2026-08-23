package middleware

import (
	"strings"

	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// Auth 校验 JWT，将 uid 注入上下文
func Auth(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(401, gin.H{"code": -1, "msg": "未提供令牌"})
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			c.AbortWithStatusJSON(401, gin.H{"code": -1, "msg": "令牌为空"})
			return
		}
		uid, name, err := auth.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"code": -1, "msg": "令牌无效或已过期"})
			return
		}
		c.Set("uid", uid)
		c.Set("uname", name)
		c.Next()
	}
}
