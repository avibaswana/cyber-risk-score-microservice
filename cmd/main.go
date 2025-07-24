package main

import (
	"log"
	"net/http"
	"os"

	"risk/internal/api/handlers"
	"risk/internal/scheduler"
	db "risk/internal/storage"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func initEnvOrFatal() {
	err := godotenv.Load()
	if err != nil {
		log.Printf(".env file not found or failed to load: %v", err)
	}

	requiredVars := []string{
		"ASSET_API_BASE_URL",
		"AGENT_API_BASE_URL",
		"VULN_API_BASE_URL",
		"ALERT_API_BASE_URL",
		"SOC_SESSION_COOKIE",
		"MONGO_URI",
		"DB_NAME",
		"COLLECTION_NAME",
	}

	for _, envVar := range requiredVars {
		if os.Getenv(envVar) == "" {
			log.Fatalf("Environment variable %s not set", envVar)
		}
	}
}

func startHTTPServer() {
	router := mux.NewRouter()
	router.HandleFunc("/api/v1/risk-scores", handlers.GetRiskScores).Methods("GET")

	log.Println("Risk Score API listening at http://localhost:8082")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}

func main() {
	initEnvOrFatal()
	db.InitMongo()

	go startHTTPServer()

	//Run cron job setup
	scheduler.ScheduleRiskRefresh()

	select {} //block forever
}










