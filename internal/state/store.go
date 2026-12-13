// Package state manages persistent Mission Control tasks and Sentinel snapshot telemetry.
package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// TaskItem represents one tracked agent mission or background job.
type TaskItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"` // pending, running, done, failed
	Detail    string `json:"detail,omitempty"`
	UpdatedAt string `json:"updatedAt"`
}

// SnapshotSummary captures the latest .agy_sentinel/SESSION_SNAPSHOT.md digest if present.
type SnapshotSummary struct {
	Found   bool   `json:"found"`
	RawText string `json:"rawText,omitempty"`
}

// MissionState is the full payload rendered by the MCP App UI and Telegram commands.
type MissionState struct {
	ProjectName      string          `json:"projectName"`
	Tasks            []TaskItem      `json:"tasks"`
	SentinelSnapshot SnapshotSummary `json:"sentinelSnapshot"`
	TelegramEnabled  bool            `json:"telegramEnabled"`
	LastAlert        string          `json:"lastAlert,omitempty"`
	UpdatedAt        string          `json:"updatedAt"`
}

// Store persists MissionState atomically on disk with thread-safe access.
type Store struct {
	mu       sync.Mutex
	filePath string
	workDir  string
	data     MissionState
}

// NewStore initializes or reloads a persistent MissionState file under dataDir.
func NewStore(dataDir string, workDir string, telegramEnabled bool) (*Store, error) {
	if dataDir == "" {
		home, _ := os.UserHomeDir()
		dataDir = filepath.Join(home, ".cache", "agy-mission-control")
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	fp := filepath.Join(dataDir, "mission_state.json")
	s := &Store{
		filePath: fp,
		workDir:  workDir,
		data: MissionState{
			ProjectName:     filepath.Base(workDir),
			Tasks:           []TaskItem{},
			TelegramEnabled: telegramEnabled,
			UpdatedAt:       nowRFC3339(),
		},
	}
	if s.data.ProjectName == "." || s.data.ProjectName == "" {
		s.data.ProjectName = "Antigravity Workspace"
	}
	_ = s.load()
	s.data.TelegramEnabled = telegramEnabled
	return s, nil
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func (s *Store) load() error {
	raw, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}
	var loaded MissionState
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return err
	}
	if loaded.Tasks == nil {
		loaded.Tasks = []TaskItem{}
	}
	s.data = loaded
	return nil
}

func (s *Store) saveLocked() error {
	s.data.UpdatedAt = nowRFC3339()
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.filePath)
}

// Snapshot reads the current MissionState merged with any active .agy_sentinel/SESSION_SNAPSHOT.md.
func (s *Store) Snapshot(cwdOverride string) MissionState {
	s.mu.Lock()
	defer s.mu.Unlock()

	if cwdOverride != "" {
		s.workDir = cwdOverride
		s.data.ProjectName = filepath.Base(cwdOverride)
	}
	out := s.data
	out.Tasks = append([]TaskItem(nil), s.data.Tasks...)
	out.SentinelSnapshot = readSentinelSnapshot(s.workDir)
	return out
}

// UpsertTask creates or updates a task entry by ID (or generates a new ID if empty).
func (s *Store) UpsertTask(id, title, status, detail string) (TaskItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if status == "" {
		status = "running"
	}
	if id == "" {
		id = fmt.Sprintf("task-%d", time.Now().UnixMilli()%1000000)
	}
	now := nowRFC3339()
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ID == id {
			if title != "" {
				s.data.Tasks[i].Title = title
			}
			s.data.Tasks[i].Status = status
			if detail != "" {
				s.data.Tasks[i].Detail = detail
			}
			s.data.Tasks[i].UpdatedAt = now
			return s.data.Tasks[i], s.saveLocked()
		}
	}

	if title == "" {
		title = id
	}
	item := TaskItem{
		ID:        id,
		Title:     title,
		Status:    status,
		Detail:    detail,
		UpdatedAt: now,
	}
	s.data.Tasks = append([]TaskItem{item}, s.data.Tasks...)
	if len(s.data.Tasks) > 40 {
		s.data.Tasks = s.data.Tasks[:40]
	}
	return item, s.saveLocked()
}

// ToggleTask cycles a task between running/pending and done.
func (s *Store) ToggleTask(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ID == id {
			if s.data.Tasks[i].Status == "done" {
				s.data.Tasks[i].Status = "running"
			} else {
				s.data.Tasks[i].Status = "done"
			}
			s.data.Tasks[i].UpdatedAt = nowRFC3339()
			return true, s.saveLocked()
		}
	}
	return false, nil
}

// ClearDone removes completed tasks from the mission board.
func (s *Store) ClearDone() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := make([]TaskItem, 0, len(s.data.Tasks))
	removed := 0
	for _, t := range s.data.Tasks {
		if t.Status == "done" {
			removed++
		} else {
			kept = append(kept, t)
		}
	}
	s.data.Tasks = kept
	return removed, s.saveLocked()
}

// RecordAlert stores the latest Telegram alert summary for UI visibility.
func (s *Store) RecordAlert(msg string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.LastAlert = strings.TrimSpace(msg)
	return s.saveLocked()
}

func readSentinelSnapshot(workDir string) SnapshotSummary {
	if workDir == "" {
		return SnapshotSummary{Found: false}
	}
	p := filepath.Join(workDir, ".agy_sentinel", "SESSION_SNAPSHOT.md")
	raw, err := os.ReadFile(p)
	if err != nil {
		return SnapshotSummary{Found: false}
	}
	txt := string(raw)
	if len(txt) > 1800 {
		txt = txt[:1800] + "\n..."
	}
	return SnapshotSummary{Found: true, RawText: txt}
}
