package main

import (
	"fmt"
	"log"
	"net/http"

	"ledger/Implementation/database"
)

func main() {
	db := database.Connect()
	defer db.Close()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintln(w, "Ledger API is running!")
	})

	http.HandleFunc("/api/jobs", createJobHandler(db))
	http.HandleFunc("/api/jobs/", getJobAttemptsHandler(db))

	fmt.Println("Database connected successfully!")
	fmt.Println("Ledger API running at http://localhost:8080")
	fmt.Println("Job submission endpoint: POST /api/jobs")
	fmt.Println("Job attempts endpoint: GET /api/jobs/{job_id}/attempts")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
