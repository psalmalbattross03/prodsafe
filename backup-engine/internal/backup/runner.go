package backup

import (
	"errors"
	"sync"
	"time"

	"github.com/Psalm-Albatross/prodsafe/backup-engine/pkg/model"
)

var (
	mu     sync.Mutex
	status = model.BackupStatus{
		State: model.StateIdle,
	}
)

func StartFakeBackup() (model.BackupStatus, error) {
	mu.Lock()
	defer mu.Unlock()

	if status.State == model.StateRunning {
		return status, errors.New("backup already running")
	}

	id := time.Now().UTC().Format("20060102-150405")
	start := time.Now().UTC()

	status = model.BackupStatus{
		ID:        id,
		State:     model.StateRunning,
		StartedAt: &start,
		Message:   "backup started",
	}

	go runFakeJob(id)

	return status, nil
}

func GetStatus() model.BackupStatus {
	mu.Lock()
	defer mu.Unlock()
	return status
}

func runFakeJob(id string) {
	time.Sleep(7 * time.Second)

	mu.Lock()
	defer mu.Unlock()

	end := time.Now().UTC()
	status.State = model.StateSuccess
	status.EndedAt = &end
	status.Message = "backup completed successfully"
}
