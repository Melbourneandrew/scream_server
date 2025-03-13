package main

import (
	"fmt"
	"net/http"
	"os"
	"scream_server/controllers"
	admin_controllers "scream_server/controllers/admin"
	"scream_server/middleware"
	"scream_server/models"
	"scream_server/util"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	loadEnvironmentVariables()

	fmt.Println(os.Getenv("SCREAM_ENVIRONMENT") == "dev")
	models.ConnectDatabase()

	r := gin.Default()
	if os.Getenv("SCREAM_ENVIRONMENT") == "dev" {
		r.Use(CORSMiddleware())
	}

	r.POST("/login", controllers.Login)
	r.POST("/admin_login", admin_controllers.AdminLogin)
	r.POST("/register", controllers.Register)

	admin := r.Group("/")
	admin.Use(middleware.AdminAuthRequired)
	admin.GET("/admin/stats", admin_controllers.GetStats)
	admin.GET("/admin/users", admin_controllers.GetAllUsers)
	admin.GET("/admin/chat_history", admin_controllers.GetChatHistoryByUser)
	admin.GET("/admin/user_profile", admin_controllers.GetUserProfile)

	authorized := r.Group("/")
	authorized.Use(middleware.AuthRequired)
	authorized.Use(middleware.RateLimit(20))

	authorized.POST("/stream_random", controllers.StreamRandom)
	authorized.POST("/chat_completion", controllers.ChatCompletion)
	authorized.POST("/user_profile_ideation", controllers.UpdateUserProfileAndGenerateQuestions)
	authorized.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.Run() // listen and serve on 0.0.0.0:8080
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "*") // Allow all headers
		c.Header("Access-Control-Allow-Methods", "POST,HEAD,PATCH, OPTIONS, GET, PUT")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func loadEnvironmentVariables() {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	requiredEnvVars := []string{
		"JWT_SECRET_KEY",
		"GEMINI_API_KEY",
		"SCREAM_ENVIRONMENT",
		"ADMIN_USERNAME",
		"ADMIN_PASSWORD",
	}
	for _, envVar := range requiredEnvVars {
		if os.Getenv(envVar) == "" {
			panic("Missing required environment variable: " + envVar)
		}
	}

	util.InitializeTokenExpiration()
	util.InitializeJWTKey()
	controllers.InitializeGeminiAPIKey()
}
