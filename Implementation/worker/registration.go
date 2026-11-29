package worker

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

func RegisterOrGetWorker(db *sql.DB, workerName string) (int, error) {
	workerName = strings.TrimSpace(workerName)
	if workerName == "" {
		return 0, fmt.Errorf("worker name cannot be empty")
	}

	var workerID int

	err := db.QueryRow(`
		SELECT worker_id
		FROM workers
		WHERE LOWER(TRIM(worker_name)) = LOWER($1)
		ORDER BY
			CASE WHEN status = 'ACTIVE' THEN 0 ELSE 1 END,
			last_heartbeat DESC NULLS LAST,
			worker_id DESC
		LIMIT 1
	`, workerName).Scan(&workerID)

	if err == sql.ErrNoRows {
		err = db.QueryRow(`
			INSERT INTO workers (worker_name, status, last_heartbeat)
			VALUES ($1, 'ACTIVE', CURRENT_TIMESTAMP)
			RETURNING worker_id
		`, workerName).Scan(&workerID)

		if err != nil {
			return 0, fmt.Errorf("could not register worker: %w", err)
		}
	} else if err != nil {
		return 0, fmt.Errorf("could not find worker: %w", err)
	} else {
		_, err = db.Exec(`
			UPDATE workers
			SET status = 'ACTIVE',
			    last_heartbeat = CURRENT_TIMESTAMP
			WHERE worker_id = $1
		`, workerID)

		if err != nil {
			return 0, fmt.Errorf("could not activate worker: %w", err)
		}
	}

	return workerID, nil
}

func UpdateHeartbeat(db *sql.DB, workerID int) error {
	result, err := db.Exec(`
		UPDATE workers
		SET status = 'ACTIVE',
		    last_heartbeat = CURRENT_TIMESTAMP
		WHERE worker_id = $1
	`, workerID)

	if err != nil {
		return fmt.Errorf("heartbeat update failed: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("worker ID %d was not found", workerID)
	}

	return nil
}

func StartHeartbeat(db *sql.DB, workerID int, interval time.Duration, stop <-chan struct{}) {
	if interval <= 0 {
		fmt.Println("Heartbeat interval must be positive")
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := UpdateHeartbeat(db, workerID); err != nil {
				fmt.Printf("Worker heartbeat error: %v\n", err)
			} else {
				fmt.Printf("Worker %d heartbeat updated\n", workerID)
			}
		case <-stop:
			return
		}
	}
}

func MarkInactiveWorkers(db *sql.DB, timeout time.Duration) (int64, error) {
	if timeout <= 0 {
		return 0, fmt.Errorf("heartbeat timeout must be positive")
	}

	result, err := db.Exec(`
		UPDATE workers
		SET status = 'INACTIVE'
		WHERE status = 'ACTIVE'
		  AND (
		      last_heartbeat IS NULL
		      OR last_heartbeat < CURRENT_TIMESTAMP - ($1 * INTERVAL '1 second')
		  )
	`, timeout.Seconds())

	if err != nil {
		return 0, fmt.Errorf("could not mark inactive workers: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rows, nil
}

func RecoverJobsFromInactiveWorkers(db *sql.DB) (int64, error) {
	result, err := db.Exec(`
		WITH recovered_attempts AS (
				UPDATE job_attempts AS a
			SET status = 'FAILED',
			    finished_at = CURRENT_TIMESTAMP
			FROM workers AS w
			WHERE a.worker_id = w.worker_id
			  AND a.status = 'RUNNING'
			  AND w.status = 'INACTIVE'
			  AND EXISTS (
			      SELECT 1
			      FROM jobs AS j
			      WHERE j.job_id = a.job_id
			        AND j.status = 'RUNNING'
			  )
			RETURNING a.job_id, a.attempt_number
		),
		recovered_jobs AS (
			SELECT job_id, MAX(attempt_number) AS max_attempt
			FROM recovered_attempts
			GROUP BY job_id
		)
		UPDATE jobs AS j
		SET status = CASE
			WHEN r.max_attempt >= $1 THEN 'DEAD_LETTER'
			ELSE 'RETRYING'
		END
		FROM recovered_jobs AS r
		WHERE j.job_id = r.job_id
		  AND j.status = 'RUNNING'
	`, MaxAttempts)

	if err != nil {
		return 0, fmt.Errorf("job recovery failed: %w", err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return count, nil
}
