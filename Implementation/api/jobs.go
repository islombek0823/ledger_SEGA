package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type JobRequest struct {
	JobName string          `json:"job_name"`
	Payload json.RawMessage `json:"payload"`
	QueueID *int            `json:"queue_id"`
}

type Job struct {
	JobID     string          `json:"job_id"`
	JobName   string          `json:"job_name"`
	Status    string          `json:"status"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt string          `json:"created_at"`
}

type JobAttempt struct {
	AttemptID     int     `json:"attempt_id"`
	JobID         string  `json:"job_id"`
	WorkerID      *int    `json:"worker_id"`
	AttemptNumber int     `json:"attempt_number"`
	Status        string  `json:"status"`
	StartedAt     *string `json:"started_at"`
	FinishedAt    *string `json:"finished_at"`
}

func generateJobID() (string, error) {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	id := hex.EncodeToString(b)

	return fmt.Sprintf("%s-%s-%s-%s-%s",
		id[0:8], id[8:12], id[12:16],
		id[16:20], id[20:32]), nil
}

func createJobHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			rows, err := db.Query(`
				SELECT job_id, job_name, status, payload, created_at
				FROM jobs
				ORDER BY created_at DESC
			`)

			if err != nil {
				http.Error(w, "Could not retrieve jobs", http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			jobs := []Job{}

			for rows.Next() {
				var job Job
				if err := rows.Scan(
					&job.JobID, &job.JobName, &job.Status,
					&job.Payload, &job.CreatedAt,
				); err != nil {
					http.Error(w, "Could not read jobs", http.StatusInternalServerError)
					return
				}
				jobs = append(jobs, job)
			}

			if err := rows.Err(); err != nil {
				http.Error(w, "Error reading jobs", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(jobs)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Only GET and POST requests are allowed", http.StatusMethodNotAllowed)
			return
		}

		var request JobRequest

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.JobName == "" {
			http.Error(w, "Invalid job request", http.StatusBadRequest)
			return
		}

		if len(request.Payload) == 0 {
			request.Payload = json.RawMessage(`{}`)
		}

		if !json.Valid(request.Payload) {
			http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
			return
		}

		if request.QueueID != nil {
			var queueExists bool
			err := db.QueryRow(`
				SELECT EXISTS (
					SELECT 1 FROM queues WHERE queue_id = $1
				)
			`, *request.QueueID).Scan(&queueExists)

			if err != nil {
				http.Error(w, "Could not validate queue", http.StatusInternalServerError)
				return
			}

			if !queueExists {
				http.Error(w, "Queue does not exist", http.StatusBadRequest)
				return
			}
		}

		jobID, err := generateJobID()
		if err != nil {
			http.Error(w, "Could not generate job ID", http.StatusInternalServerError)
			return
		}

		_, err = db.Exec(`
			INSERT INTO jobs (job_id, job_name, payload, status, queue_id)
			VALUES ($1, $2, $3, $4, $5)
		`, jobID, request.JobName, string(request.Payload), "QUEUED", request.QueueID)

		if err != nil {
			http.Error(w, "Could not save job to database", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]interface{}{
			"job_id":   jobID,
			"job_name": request.JobName,
			"status":   "QUEUED",
			"queue_id": request.QueueID,
			"message":  "Job submitted successfully",
		})
	}
}

func getJobAttemptsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Only GET requests are allowed", http.StatusMethodNotAllowed)
			return
		}

		jobID := strings.TrimPrefix(r.URL.Path, "/api/jobs/")
		jobID = strings.TrimSuffix(jobID, "/attempts")

		if jobID == "" || strings.Contains(jobID, "/") {
			http.NotFound(w, r)
			return
		}

		rows, err := db.Query(`
			SELECT attempt_id, job_id, worker_id,
			       attempt_number, status, started_at, finished_at
			FROM job_attempts
			WHERE job_id = $1
			ORDER BY attempt_number ASC
		`, jobID)

		if err != nil {
			http.Error(w, "Could not retrieve job attempts", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		attempts := []JobAttempt{}

		for rows.Next() {
			var attempt JobAttempt
			var startedAt, finishedAt sql.NullTime

			err := rows.Scan(
				&attempt.AttemptID,
				&attempt.JobID,
				&attempt.WorkerID,
				&attempt.AttemptNumber,
				&attempt.Status,
				&startedAt,
				&finishedAt,
			)

			if err != nil {
				http.Error(w, "Could not read job attempts", http.StatusInternalServerError)
				return
			}

			if startedAt.Valid {
				value := startedAt.Time.Format("2006-01-02 15:04:05")
				attempt.StartedAt = &value
			}

			if finishedAt.Valid {
				value := finishedAt.Time.Format("2006-01-02 15:04:05")
				attempt.FinishedAt = &value
			}

			attempts = append(attempts, attempt)
		}

		if err := rows.Err(); err != nil {
			http.Error(w, "Error reading job attempts", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(attempts)
	}
}
