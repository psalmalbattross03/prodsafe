package apiserver

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Psalm-Albatross/prodsafe/backup-engine/internal/backup"
)

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	resp := map[string]interface{}{
		"status":    "UP",
		"component": "prodsafe-engine",
		"time":      time.Now().UTC(),
		"developer": "Sandesh R",
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func runBackupHandler(w http.ResponseWriter, _ *http.Request) {
	result, err := backup.StartFakeBackup()
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func backupStatusHandler(w http.ResponseWriter, _ *http.Request) {
	status := backup.GetStatus()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(status)
}
