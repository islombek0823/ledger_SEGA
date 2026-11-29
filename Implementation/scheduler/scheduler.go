package scheduler

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

type Schedule struct {
	ID   int
	Name string
	Cron string
}

func newUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func matchesField(field string, value int) bool {
	if field == "*" {
		return true
	}

	for _, part := range strings.Split(field, ",") {
		if strings.Contains(part, "-") {
			bounds := strings.SplitN(part, "-", 2)
			if len(bounds) != 2 {
				continue
			}
			start, err1 := strconv.Atoi(bounds[0])
			end, err2 := strconv.Atoi(bounds[1])
			if err1 == nil && err2 == nil && value >= start && value <= end {
				return true
			}
		} else {
			n, err := strconv.Atoi(part)
			if err == nil && n == value {
				return true
			}
		}
	}
	return false
}

func cronMatches(expression string, now time.Time) bool {
	fields := strings.Fields(expression)
	if len(fields) != 5 {
		return false
	}

	return matchesField(fields[0], now.Minute()) &&
		matchesField(fields[1], now.Hour()) &&
		matchesField(fields[2], now.Day()) &&
		matchesField(fields[3], int(now.Month())) &&
		matchesField(fields[4], int(now.Weekday()))
}

func checkSchedules(db *sql.DB) {
	rows, err := db.Query(`
		SELECT schedule_id, schedule_name, cron_expression
		FROM schedules
		WHERE status = 'active'
	`)
	if err != nil {
		log.Println("Scheduler: could not read schedules:", err)
		return
	}

	var schedules []Schedule
	for rows.Next() {
		var s Schedule
		if err := rows.Scan(&s.ID, &s.Name, &s.Cron); err != nil {
			log.Println("Scheduler: could not read schedule:", err)
			continue
		}
		schedules = append(schedules, s)
	}
	rows.Close()

	now := time.Now()

	for _, s := range schedules {
		if !cronMatches(s.Cron, now) {
			continue
		}

		var exists bool
		err := db.QueryRow(`
			SELECT EXISTS (
				SELECT 1
				FROM jobs
				WHERE schedule_id = $1
				  AND created_at::date = CURRENT_DATE
			)
		`, s.ID).Scan(&exists)

		if err != nil {
			log.Println("Scheduler: duplicate check failed:", err)
			continue
		}

		if exists {
			continue
		}

		id, err := newUUID()
		if err != nil {
			log.Println("Scheduler: could not generate job ID:", err)
			continue
		}

		_, err = db.Exec(`
			INSERT INTO jobs
				(job_id, schedule_id, job_name, payload, status)
			VALUES
				($1, $2, $3, $4::jsonb, 'QUEUED')
		`, id, s.ID, "Daily Report", `{"report":"daily"}`)

		if err != nil {
			log.Println("Scheduler: could not create job:", err)
			continue
		}

		log.Printf("Scheduler: created Daily Report job for schedule %d", s.ID)
	}
}

func Start(db *sql.DB, interval time.Duration) {
	log.Println("Scheduler started.")
	checkSchedules(db)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		checkSchedules(db)
	}
}
