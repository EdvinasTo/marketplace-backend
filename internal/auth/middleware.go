package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const currentUserContextKey = "auth.current_user"

func CurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	userID, ok := c.Get(currentUserContextKey)
	if !ok {
		return uuid.Nil, false
	}
	subject, ok := userID.(uuid.UUID)
	return subject, ok
}

func AuthMiddleware(secret string) gin.HandlerFunc {
	tokens := newTokenService(secret)
	return func(c *gin.Context) {
		if err := tokens.validateSecret(); err != nil {
			c.Status(http.StatusInternalServerError)
			c.Abort()
			return
		}

		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.Status(http.StatusUnauthorized)
			c.Abort()
			return
		}

		claims, err := tokens.validate(parts[1])
		if err != nil {
			c.Status(http.StatusUnauthorized)
			c.Abort()
			return
		}
		subject, err := uuid.Parse(claims.Subject)
		if err != nil {
			c.Status(http.StatusUnauthorized)
			c.Abort()
			return
		}

		c.Set(currentUserContextKey, subject)
		c.Next()
	}
}
