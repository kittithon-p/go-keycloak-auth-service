package main

import (
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/kittithon-p/go-keycloak-auth-service/internal/config"
	"github.com/kittithon-p/go-keycloak-auth-service/internal/database"
	"github.com/kittithon-p/go-keycloak-auth-service/internal/handlers"
	"github.com/kittithon-p/go-keycloak-auth-service/internal/middleware"
	"github.com/kittithon-p/go-keycloak-auth-service/pkg/keycloak"
	_ "github.com/kittithon-p/go-keycloak-auth-service/docs"
)

// @title Keycloak Auth Service API
// @version 1.0
// @description Authentication service using Keycloak, JWT, and MongoDB
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	cfg := config.Load()

	db, err := database.NewMongoDB(cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer db.Close()
	log.Println("Connected to MongoDB successfully")

	kcClient := keycloak.NewClient(
		cfg.KeycloakURL,
		cfg.KeycloakRealm,
		cfg.KeycloakClient,
		cfg.KeycloakSecret,
	)
	log.Println("Keycloak client initialized")

	authHandler := handlers.NewAuthHandler(db, kcClient)
	authMiddleware := middleware.NewAuthMiddleware(kcClient)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"message": "Service is running",
		})
	})

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)

			protected := auth.Group("")
			protected.Use(authMiddleware.RequireAuth())
			{
				protected.GET("/profile", authHandler.GetProfile)
			}
		}
	}

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
