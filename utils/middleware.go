package utils

import (
	"live-be/models"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates JWT token
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			RespondWithAPIError(c, ErrUnauthorizedError())
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			RespondWithAPIError(c, NewAPIError(ErrInvalidInput, "Invalid authorization header format", 400))
			c.Abort()
			return
		}

		token := tokenParts[1]
		claims, err := ValidateJWT(token)
		if err != nil {
			RespondWithAPIError(c, NewAPIError(ErrTokenInvalid, "Invalid or expired token", 401))
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", claims.UserID)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

// StreamerOnlyMiddleware ensures only streamers can access
func StreamerOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("user_role")
		if role != "streamer" {
			RespondWithAPIError(c, NewAPIError(ErrForbidden, "Access denied: Streamers only", 403))
			c.Abort()
			return
		}
		c.Next()
	}
}

// AdminOnlyMiddleware ensures only admins can access
func AdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("user_role")
		if role != string(models.RoleAdmin) {
			RespondWithAPIError(c, NewAPIError(ErrForbidden, "Access denied: Admins only", 403))
			c.Abort()
			return
		}
		c.Next()
	}
}

// AdminOrStreamerMiddleware allows both admins and streamers to access
func AdminOrStreamerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("user_role")
		if role != string(models.RoleAdmin) && role != string(models.RoleStreamer) {
			RespondWithAPIError(c, NewAPIError(ErrForbidden, "Access denied: Admins or Streamers only", 403))
			c.Abort()
			return
		}
		c.Next()
	}
}

// ResourceOwnerOrAdminMiddleware allows resource owner or admin to access
func ResourceOwnerOrAdminMiddleware(resourceUserIDParam string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		userRole := c.GetString("user_role")
		resourceUserID := c.Param(resourceUserIDParam)

		// Admin can access everything
		if userRole == string(models.RoleAdmin) {
			c.Next()
			return
		}

		// Resource owner can access their own data
		if userID == resourceUserID {
			c.Next()
			return
		}

		RespondWithAPIError(c, NewAPIError(ErrForbidden, "Access denied: You can only access your own data", 403))
		c.Abort()
	}
}
