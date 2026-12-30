package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Reports live in SQLite beside the other state, so audit history survives
// browser changes and project removal from the sidebar.
func (s *Server) reportsDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath.Join(filepath.Dir(s.historyPath), "cyclotopus.db"))
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS flow_runs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		task TEXT NOT NULL,
		started_at TEXT NOT NULL,
		total_ms INTEGER NOT NULL,
		agents INTEGER NOT NULL,
		failed INTEGER NOT NULL,
		steps TEXT NOT NULL
	)`)
	return db, err
}

func (s *Server) recordFlowRun(project, task string, totalMs int64, agents, failed int, steps any) {
	db, err := s.reportsDB()
	if err != nil {
		return
	}
	defer db.Close()
	raw, _ := json.Marshal(steps)
	_, _ = db.Exec(`INSERT INTO flow_runs (project, task, started_at, total_ms, agents, failed, steps) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		project, task, time.Now().Format(time.RFC3339), totalMs, agents, failed, string(raw))
}

func (s *Server) handleReports(w http.ResponseWriter, r *http.Request) {
	db, err := s.reportsDB()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, project, task, started_at, total_ms, agents, failed, steps FROM flow_runs ORDER BY id DESC LIMIT 200`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type run struct {
		ID        int64           `json:"id"`
		Project   string          `json:"project"`
		Task      string          `json:"task"`
		StartedAt string          `json:"started_at"`
		TotalMs   int64           `json:"total_ms"`
		Agents    int             `json:"agents"`
		Failed    int             `json:"failed"`
		Steps     json.RawMessage `json:"steps"`
	}
	runs := []run{}
	for rows.Next() {
		var item run
		var steps string
		if err := rows.Scan(&item.ID, &item.Project, &item.Task, &item.StartedAt, &item.TotalMs, &item.Agents, &item.Failed, &steps); err == nil {
			item.Steps = json.RawMessage(steps)
			runs = append(runs, item)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
}
