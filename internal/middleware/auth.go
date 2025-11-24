package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/kittithon-p/go-keycloak-auth-service/internal/models"
	"github.com/kittithon-p/go-keycloak-auth-service/pkg/keycloak"
)

type AuthMiddleware struct {
	keycloak *keycloak.Client
}

func NewAuthMiddleware(kc *keycloak.Client) *AuthMiddleware {
	return &AuthMiddleware{
		keycloak: kc,
	}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error:   "unauthorized",
				Message: "Authorization header is required",
			})
			c.Abort()
			return
		}

		bearerToken := strings.Split(authHeader, " ")
		if len(bearerToken) != 2 || bearerToken[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error:   "unauthorized",
				Message: "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		tokenString := bearerToken[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return nil, nil
		}, jwt.WithoutClaimsValidation())

		if err == nil && token != nil {
			if claims, ok := token.Claims.(jwt.MapClaims); ok {
				if username, ok := claims["preferred_username"].(string); ok {
					c.Set("username", username)
				}
				if sub, ok := claims["sub"].(string); ok {
					c.Set("user_id", sub)
				}
			}
		}

		ctx := context.Background()
		_, err = m.keycloak.VerifyToken(ctx, tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error:   "unauthorized",
				Message: "Invalid or expired token",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
