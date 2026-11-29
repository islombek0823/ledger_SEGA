package main

import (
	"fmt"
	"log"
	"time"

	"ledger/Implementation/database"
	"ledger/Implementation/scheduler"
	"ledger/Implementation/worker"
)

func main() {
	db := database.Connect()
	defer db.Close()

	workerID, err := worker.RegisterOrGetWorker(db, "worker-01")
	if err != nil {
		log.Fatal("Worker registration failed:", err)
	}

	fmt.Printf("Ledger Worker connected! Worker ID: %d\n", workerID)

	stopHeartbeat := make(chan struct{})
	defer close(stopHeartbeat)

	go worker.StartHeartbeat(db, workerID, 10*time.Second, stopHeartbeat)

	fmt.Println("Worker heartbeat started.")
	go scheduler.Start(db, 10*time.Second)
	fmt.Println("Waiting for queued jobs...")

	for {
		err := worker.ProcessNextJob(db, workerID)

		if err != nil {
			log.Println("Worker error:", err)
		}

		time.Sleep(5 * time.Second)
	}
}
