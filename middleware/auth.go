package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"github.com/yourusername/bookmyshow/config"
	"github.com/yourusername/bookmyshow/models"
	"gorm.io/gorm"
)

// Claims represents the JWT claims structure
type Claims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.StandardClaims
}

// AuthMiddleware creates a middleware for authentication
func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := extractToken(c)
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized: missing token"})
			c.Abort()
			return
		}

		claims, err := validateToken(tokenString, cfg.JWTSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized: invalid token"})
			c.Abort()
			return
		}

		// Store user info in the context
		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		
		c.Next()
	}
}

// AdminMiddleware ensures that the user has admin role
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != models.RoleAdmin {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden: admin access required"})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// GetUserFromContext returns the user information from the context
func GetUserFromContext(c *gin.Context) (uint, string, string, error) {
	userID, userIDExists := c.Get("userID")
	email, emailExists := c.Get("email")
	role, roleExists := c.Get("role")
	
	if !userIDExists || !emailExists || !roleExists {
		return 0, "", "", errors.New("user context not found")
	}
	
	return userID.(uint), email.(string), role.(string), nil
}

// GetUserID returns the user ID from the context
func GetUserID(c *gin.Context) (uint, error) {
	userID, exists := c.Get("userID")
	if !exists {
		return 0, errors.New("user ID not found")
	}
	
	return userID.(uint), nil
}

// GetUserRole returns the user role from the context
func GetUserRole(c *gin.Context) (string, error) {
	role, exists := c.Get("role")
	if !exists {
		return "", errors.New("user role not found")
	}
	
	return role.(string), nil
}

// DBMiddleware injects the database connection into the request context
func DBMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	}
}

// GetDB returns the database connection from the context
func GetDB(c *gin.Context) (*gorm.DB, error) {
	db, exists := c.Get("db")
	if !exists {
		return nil, errors.New("database not found in context")
	}
	
	return db.(*gorm.DB), nil
}

// extractToken extracts the JWT token from the Authorization header
func extractToken(c *gin.Context) string {
	bearerToken := c.GetHeader("Authorization")
	if len(bearerToken) > 7 && strings.ToUpper(bearerToken[0:7]) == "BEARER " {
		return bearerToken[7:]
	}
	return ""
}

// validateToken validates the JWT token and returns the claims
func validateToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	
	if err != nil {
		return nil, err
	}
	
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	
	return nil, errors.New("invalid token")
} 