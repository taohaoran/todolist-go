package middleware

import (
	"net/http"
	"strings"

	"todolist-go/internal/dto"
	"todolist-go/internal/service"

	"github.com/gin-gonic/gin"
)

func AuthRequired(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Error(http.StatusUnauthorized, "missing or malformed token"))
			return
		}

		userID, err := authService.ParseToken(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Error(http.StatusUnauthorized, "invalid or expired token"))
			return
		}

		c.Set("userID", userID)
		c.Next()
	}
}
