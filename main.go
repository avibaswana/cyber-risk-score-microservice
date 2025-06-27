package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"risk/internal/db"
	"risk/internal/routes"
	"syscall"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := db.ConnectMongo(); err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer db.DisconnectMongoDB()

	router := routes.SetupRouter()

	router.Use(func(c *gin.Context) {
		if c.Request.URL.Path == "/favicon.ico" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	go func() {
		fmt.Printf("Server is running on port %s ... \n", port)
		err := router.Run(":" + port)
		if err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-stop
	fmt.Println("Stopping server ...")
}
