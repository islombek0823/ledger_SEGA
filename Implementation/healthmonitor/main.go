package main

import (
	"fmt"
	"log"
	"time"

	"ledger/Implementation/database"
	"ledger/Implementation/worker"
)

func main() {
	db := database.Connect()
	defer db.Close()

	fmt.Println("Ledger Health Monitor started.")
	fmt.Println("Checking worker heartbeats every 5 seconds...")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		count, err := worker.MarkInactiveWorkers(db, 30*time.Second)
		if err != nil {
			log.Println("Healthcheck error:", err)
			continue
		}

		if count > 0 {
			log.Printf("Detected failure: marked %d worker(s) INACTIVE", count)
		}

		recovered, err := worker.RecoverJobsFromInactiveWorkers(db)
		if err != nil {
			log.Println("Job recovery error:", err)
			continue
		}

		if recovered > 0 {
			log.Printf("Recovered %d job(s) from inactive workers", recovered)
		}
	}
}
