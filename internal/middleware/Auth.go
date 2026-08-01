package middleware

import (
	"crypto/subtle"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type TokenValidator interface {
	Validate(token string) (uint, error)
}

type staticKeyValidator struct {
	ExpectedKey string
	MockUserID  uint
}

func NewTokenValidator(expectedKey string, mockUserID uint) *staticKeyValidator {
	return &staticKeyValidator{
		ExpectedKey: expectedKey,
		MockUserID:  mockUserID,
	}
}

func (v *staticKeyValidator) Validate(token string) (uint, error) {

	if subtle.ConstantTimeCompare([]byte(token), []byte(v.ExpectedKey)) == 1 {
		return v.MockUserID, nil
	}

	return 0, ErrInvalidApiKey
}

func RequireAuth(v TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			log.Printf("error401: %v", ErrMissingToken)
			return
		}

		token := strings.TrimPrefix(header, "Bearer ")
		userID, err := v.Validate(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or expired token"})
			return
		}

		c.Set("authUserID", userID)
		c.Next()
	}
}
