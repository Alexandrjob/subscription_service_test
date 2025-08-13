package main

import (
	"database/sql"
	"fmt"
	"go-subscription-service/internal/handlers"
	"go-subscription-service/internal/repositories"
	"go-subscription-service/internal/services"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "go-subscription-service/docs"
)

const (
	maxRetries = 10
	retryDelay = 5 * time.Second
)

func connectDB(dbURL string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 0; i < maxRetries; i++ {
		log.Printf("Attempting to connect to database (attempt %d/%d)", i+1, maxRetries)
		db, err = sql.Open("postgres", dbURL)
		if err != nil {
			log.Printf("Error opening database: %v", err)
			time.Sleep(retryDelay)
			continue
		}

		err = db.Ping()
		if err == nil {
			log.Println("Successfully connected to database!")
			return db, nil
		}

		log.Printf("Error pinging database: %v", err)
		db.Close()
		time.Sleep(retryDelay)
	}

	return nil, fmt.Errorf("failed to connect to database after %d retries", maxRetries)
}

// @title Subscription Service API
// @version 1.0
// @description This is a sample service for managing user subscriptions.
// @host localhost:8080
// @BasePath /
func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://user:password@localhost:5432/subscriptions_db?sslmode=disable"
	}

	db, err := connectDB(dbURL)
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer db.Close()

	m, err := migrate.New(
		"file://migrations",
		dbURL,
	)
	if err != nil {
		log.Fatalf("Could not create migrate instance: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Could not run migrations: %v", err)
	}
	log.Println("Migrations applied successfully!")

	router := gin.Default()

	subscriptionRepo := repositories.NewSubscriptionRepository(db)
	subscriptionService := services.NewSubscriptionService(subscriptionRepo)
	subscriptionHandler := handlers.NewSubscriptionHandler(subscriptionService)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.POST("/subscriptions", subscriptionHandler.CreateSubscription)
	router.GET("/subscriptions/:id", subscriptionHandler.GetSubscription)
	router.GET("/subscriptions", subscriptionHandler.ListSubscriptions)
	router.PUT("/subscriptions/:id", subscriptionHandler.UpdateSubscription)
	router.DELETE("/subscriptions/:id", subscriptionHandler.DeleteSubscription)

	router.GET("/subscriptions/total", subscriptionHandler.GetTotalSubscriptionCost)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
