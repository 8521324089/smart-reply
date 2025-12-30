package middleware

import (
	"fmt"
	"net/http"
	"smart-reply/config"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			c.Abort()
			return
		}

		// Accept either raw token or "Bearer <token>" header value
		if parts := strings.SplitN(tokenString, " ", 2); len(parts) == 2 {
			if strings.ToLower(parts[0]) == "bearer" {
				tokenString = parts[1]
			}
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(config.JWTSecret), nil
		})

		if err != nil || token == nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			c.Abort()
			return
		}

		// pull phone claim safely and store as string in context
		var phone string
		if p, ok := claims["phone"].(string); ok {
			phone = p
		} else {
			// fallback to formatting whatever value is present
			phone = fmt.Sprintf("%v", claims["phone"])
		}

		c.Set("phone", phone)
		c.Next()
	}
}
