package scheduler

import (
	"log"

	"risk/internal/api/handlers"
	"github.com/robfig/cron/v3"
)

// ScheduleRiskRefresh sets up the cron job
func ScheduleRiskRefresh() {
	log.Println("🕒 Scheduling risk score refresh job...")

	// Run once at startup
	go handlers.RunRiskScoreRefresh()

	// Setup cron to run every day at midnight
	c := cron.New()
	_, err := c.AddFunc("*/15 * * * *", handlers.RunRiskScoreRefresh)
	if err != nil {
		log.Fatalf("Failed to schedule cron job: %v", err)
	}
	c.Start()

	log.Println("Cron job scheduled to run every day at midnight.")
}



