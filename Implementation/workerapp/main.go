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

	// Register this worker or retrieve its existing ID.
	workerID, err := worker.RegisterOrGetWorker(db, "worker-01")
	if err != nil {
		log.Fatal("Worker registration failed:", err)
	}

	fmt.Printf("Ledger Worker connected! Worker ID: %d\n", workerID)

	// Send a heartbeat every 10 seconds.
	stopHeartbeat := make(chan struct{})
	defer close(stopHeartbeat)

	go worker.StartHeartbeat(db, workerID, 10*time.Second, stopHeartbeat)

	fmt.Println("Worker heartbeat started.")
	fmt.Println("Waiting for queued jobs...")

	for {
		err := worker.ProcessNextJob(db, workerID)

		if err != nil {
			log.Println("Worker error:", err)
		}

		time.Sleep(5 * time.Second)
	}
}
