package controllers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/muhammadirfanmubasyir-sys/golang-jwt-auth/initializers"
	"github.com/muhammadirfanmubasyir-sys/golang-jwt-auth/models"
	"golang.org/x/crypto/bcrypt"
)

func SignUp(c *gin.Context) {
	fmt.Println("IN SIGNUP CONTROLLER...")

	// Get the email and password from the request body
	var body struct {
		Name     string
		Email    string
		Password string
	}

	if err := c.Bind(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error binding request body: " + err.Error()})
		return
	}

	// Hash the password
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), 14)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error hashing password: " + err.Error()})
		return
	}

	// Create the user in the database
	user := &models.User{Name: body.Name, Email: body.Email, Password: string(hashPassword)}

	result := initializers.DB.Create(user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating user: " + result.Error.Error()})
		return
	}

	// Return a success response
	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully", "user": user})
}

func Login(c *gin.Context) {
	// Get the email and password from the request body
	var body struct {
		Email    string
		Password string
	}

	if err := c.Bind(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error binding request body: " + err.Error()})
		return
	}

	// Find the user in the database
	var user models.User
	result := initializers.DB.Where("email = ?", body.Email).First(&user)
	if result.Error != nil || result.RowsAffected == 0 || user.ID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Check the password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Generate a JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	// Sign and get the complete encoded token as a string using the secret
	var mySigningKey = []byte(os.Getenv("SECRET"))
	signedToken, err := token.SignedString(mySigningKey)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error signing token: " + err.Error()})
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("Authorization", signedToken, 3600*24, "", "", false, true)
	fmt.Println("SET COOKIE: ", signedToken)

	// Return a success response
	c.JSON(http.StatusOK, gin.H{"message": "Login successful", "token": signedToken})
}

func Validate(c *gin.Context) {
	fmt.Println("IN VALIDATE CONTROLLER...")

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	fmt.Println("USER FROM CONTEXT: ", user)

	c.JSON(http.StatusOK, gin.H{
		"message": user.(models.User).Name + " is authenticated",
	})
}
