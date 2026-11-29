package worker

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
)

const MaxAttempts = 3

// Simulate job execution.
// A payload with simulate_failure=true will intentionally fail.
func executeJob(payload []byte) error {
	var data map[string]interface{}

	if err := json.Unmarshal(payload, &data); err != nil {
		return err
	}

	if shouldFail, ok := data["simulate_failure"].(bool); ok && shouldFail {
		return fmt.Errorf("simulated job failure")
	}

	return nil
}

func ProcessNextJob(db *sql.DB, workerID int) error {

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var jobID string
	var jobName string
	var payload []byte

	err = tx.QueryRow(`
		SELECT jobs.job_id, jobs.job_name, jobs.payload
                FROM jobs
                LEFT JOIN queues q ON jobs.queue_id = q.queue_id
                WHERE jobs.status IN ('QUEUED', 'RETRYING')
                ORDER BY
                    CASE WHEN q.queue_id IS NULL THEN 1 ELSE 0 END ASC,
                    q.priority ASC NULLS LAST,
                    jobs.created_at ASC
                LIMIT 1
                FOR UPDATE OF jobs SKIP LOCKED
	`).Scan(&jobID, &jobName, &payload)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}

	var attemptNumber int

	err = tx.QueryRow(`
		SELECT COALESCE(MAX(attempt_number), 0) + 1
		FROM job_attempts
		WHERE job_id = $1
	`, jobID).Scan(&attemptNumber)

	if err != nil {
		return err
	}

	if attemptNumber > MaxAttempts {
		_, err = tx.Exec(`
			UPDATE jobs SET status = 'DEAD_LETTER'
			WHERE job_id = $1
		`, jobID)
		if err != nil {
			return err
		}
		return tx.Commit()
	}

	_, err = tx.Exec(`
		UPDATE jobs SET status = 'RUNNING'
		WHERE job_id = $1
	`, jobID)

	if err != nil {
		return err
	}

	var attemptID int

	fmt.Printf("DEBUG: jobID=%s, workerID=%d, attemptNumber=%d\n", jobID, workerID, attemptNumber)

	err = tx.QueryRow(`
		INSERT INTO job_attempts
		(job_id, worker_id, attempt_number, status, started_at)
		VALUES ($1, $2, $3, 'RUNNING', CURRENT_TIMESTAMP)
		RETURNING attempt_id
	`, jobID, workerID, attemptNumber).Scan(&attemptID)

	if err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	log.Printf("Processing job: %s (%s)", jobName, jobID)
	log.Printf("Attempt number: %d", attemptNumber)
	fmt.Printf("Job payload: %s\n", string(payload))

	executionErr := executeJob(payload)

	if executionErr != nil {
		log.Printf("Job failed: %v", executionErr)

		_, err = db.Exec(`
			UPDATE job_attempts
			SET status = 'FAILED',
			    finished_at = CURRENT_TIMESTAMP
			WHERE attempt_id = $1
		`, attemptID)

		if err != nil {
			return err
		}

		nextStatus := "RETRYING"
		if attemptNumber >= MaxAttempts {
			nextStatus = "DEAD_LETTER"
		}

		_, err = db.Exec(`
			UPDATE jobs SET status = $1
			WHERE job_id = $2
		`, nextStatus, jobID)

		if err != nil {
			return err
		}

		log.Printf("Job status updated to: %s", nextStatus)
		return nil
	}

	_, err = db.Exec(`
		UPDATE job_attempts
		SET status = 'SUCCEEDED',
		    finished_at = CURRENT_TIMESTAMP
		WHERE attempt_id = $1
	`, attemptID)

	if err != nil {
		return err
	}

	_, err = db.Exec(`
		UPDATE jobs SET status = 'SUCCEEDED'
		WHERE job_id = $1
	`, jobID)

	if err != nil {
		return err
	}

	log.Printf("Job completed successfully: %s", jobID)

	return nil
}
