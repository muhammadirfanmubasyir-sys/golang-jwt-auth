package main

import (
	"github.com/muhammadirfanmubasyir-sys/golang-jwt-auth/controllers"
	"github.com/muhammadirfanmubasyir-sys/golang-jwt-auth/initializers"
	"github.com/muhammadirfanmubasyir-sys/golang-jwt-auth/middleware"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
	initializers.SyncDatabase()
}

func main() {
	println("IN MAIN: Bismillah!!!")

	r := gin.Default()

	// Define a simple POST endpoint
	r.POST("/sign-up", controllers.SignUp)
	r.POST("/login", controllers.Login)
	r.GET("/validate", middleware.RequireAuth(), controllers.Validate)

	r.Run() // listen and serve on 3000
}
