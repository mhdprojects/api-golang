package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"mhdprojects.com/go-backend-projects/internal/repository"
)

func AuthMiddleware(jwtSecret string, br repository.BlacklistRepository) gin.HandlerFunc {
	secret := []byte(jwtSecret)
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		raw := strings.TrimPrefix(h, "Bearer ")

		// cek blacklist
		if bl, _ := br.IsBlacklisted(raw); bl {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token revoked"})
			return
		}

		tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return secret, nil
		})
		if err != nil || !tok.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		claims := tok.Claims.(jwt.MapClaims)
		c.Set("user_id", toUint(claims["sub"]))
		c.Set("email", claims["email"])
		c.Set("name", claims["name"])
		c.Next()
	}
}

func toUint(v any) uint {
	switch t := v.(type) {
	case float64:
		return uint(t)
	case string:
		if i, err := strconv.Atoi(t); err == nil {
			return uint(i)
		}
	}
	return 0
}
