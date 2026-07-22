package pulse

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"deploy-platform/api/internal/deploy"
)

type Monitor struct {
	db       *sql.DB
	deployer *deploy.Service
	interval time.Duration
	client   *http.Client

	mu    sync.Mutex
	fails map[string]int
}

func New(db *sql.DB, deployer *deploy.Service, intervalSec int) *Monitor {
	if intervalSec < 15 {
		intervalSec = 15
	}
	return &Monitor{
		db:       db,
		deployer: deployer,
		interval: time.Duration(intervalSec) * time.Second,
		client: &http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
		fails: make(map[string]int),
	}
}

// Start runs the Pulse loop until ctx is cancelled.
func (m *Monitor) Start(ctx context.Context) {
	log.Printf("Pulse: checking fleet every %s", m.interval)
	t := time.NewTicker(m.interval)
	defer t.Stop()

	m.tick(ctx)
	for {
		select {
		case <-ctx.Done():
			log.Printf("Pulse: stopped")
			return
		case <-t.C:
			m.tick(ctx)
		}
	}
}

type target struct {
	ID    string
	Alias string
	Port  int
}

func (m *Monitor) tick(ctx context.Context) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, alias, internal_port FROM apps
		WHERE internal_port > 0
		  AND status IN ('running', 'healthy', 'unhealthy')`)
	if err != nil {
		log.Printf("Pulse: list apps: %v", err)
		return
	}
	defer rows.Close()

	var targets []target
	for rows.Next() {
		var t target
		if err := rows.Scan(&t.ID, &t.Alias, &t.Port); err != nil {
			continue
		}
		targets = append(targets, t)
	}

	for _, t := range targets {
		m.checkOne(ctx, t)
	}
}

func (m *Monitor) checkOne(ctx context.Context, t target) {
	url := fmt.Sprintf("http://127.0.0.1:%d/", t.Port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return
	}

	res, err := m.client.Do(req)
	ok := err == nil && res != nil && res.StatusCode < 500
	if res != nil {
		res.Body.Close()
	}

	if ok {
		m.mu.Lock()
		m.fails[t.ID] = 0
		m.mu.Unlock()
		m.setStatus(t.ID, "healthy")
		return
	}

	m.mu.Lock()
	m.fails[t.ID]++
	fails := m.fails[t.ID]
	m.mu.Unlock()

	m.setStatus(t.ID, "unhealthy")
	log.Printf("Pulse: %s unhealthy (fail %d): %v", t.Alias, fails, err)

	if fails == 2 {
		log.Printf("Pulse: auto-restarting %s", t.Alias)
		if err := m.deployer.RestartApp(ctx, t.ID, t.Alias, t.Port); err != nil {
			log.Printf("Pulse: restart %s failed: %v", t.Alias, err)
			return
		}
		m.mu.Lock()
		m.fails[t.ID] = 0
		m.mu.Unlock()
		m.setStatus(t.ID, "healthy")
	}
}

func (m *Monitor) setStatus(appID, status string) {
	_, err := m.db.Exec(
		`UPDATE apps SET status = ?, updated_at = ? WHERE id = ? AND status IN ('running', 'healthy', 'unhealthy')`,
		status, time.Now().UTC().Format(time.RFC3339), appID,
	)
	if err != nil {
		log.Printf("Pulse: update status: %v", err)
	}
}
