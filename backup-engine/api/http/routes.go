package apiserver

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/api/v1/health", healthHandler)
	s.mux.HandleFunc("/api/v1/backup/run", runBackupHandler)
	s.mux.HandleFunc("/api/v1/backup/status", backupStatusHandler)
}
