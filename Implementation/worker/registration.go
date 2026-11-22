package worker

import (
	"database/sql"
	"fmt"
	"time"
)

// RegisterOrGetWorker finds an existing worker or registers a new one.
func RegisterOrGetWorker(db *sql.DB, workerName string) (int, error) {
	var workerID int

	err := db.QueryRow(`
		SELECT worker_id
		FROM workers
		WHERE worker_name = $1
		ORDER BY worker_id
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

// UpdateHeartbeat refreshes the worker's last heartbeat timestamp.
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

// StartHeartbeat sends a heartbeat every interval until stop is closed.
func StartHeartbeat(db *sql.DB, workerID int, interval time.Duration, stop <-chan struct{}) {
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
