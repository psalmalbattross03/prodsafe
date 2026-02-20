package model

import "time"

type BackupState string

const (
	StateIdle    BackupState = "IDLE"
	StateRunning BackupState = "RUNNING"
	StateSuccess BackupState = "SUCCESS"
	StateFailed  BackupState = "FAILED"
)

type BackupStatus struct {
	ID        string      `json:"id"`
	State     BackupState `json:"state"`
	StartedAt *time.Time  `json:"started_at,omitempty"`
	EndedAt   *time.Time  `json:"ended_at,omitempty"`
	Message   string      `json:"message,omitempty"`
}
