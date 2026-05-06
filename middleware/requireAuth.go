package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/muhammadirfanmubasyir-sys/golang-jwt-auth/initializers"
	"github.com/muhammadirfanmubasyir-sys/golang-jwt-auth/models"
)

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("IN REQUIRE AUTH MIDDLEWARE...")
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing authorization header"})
			c.Abort()
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		var mySigningKey = []byte(os.Getenv("SECRET"))

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return mySigningKey, nil

		}, jwt.WithValidMethods([]string{"HS256"}))

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if time.Now().Unix() > int64(claims["exp"].(float64)) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Token has expired"})
				c.Abort()
				return
			}

			var user models.User
			initializers.DB.First(&user, claims["sub"])

			if user.ID == 0 {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
				c.Abort()
				return
			}

			c.Set("user", user)
			fmt.Println("USER FOUND: ", user)
			fmt.Println("USER ID FROM TOKEN: ", claims["sub"])

			c.Next()

		} else {
			fmt.Println("Invalid token claims: ", err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

	}
}
