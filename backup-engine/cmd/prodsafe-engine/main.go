package main

import (
	"log"

	apiserver "github.com/Psalm-Albatross/prodsafe/backup-engine/api/http"
)

func main() {
	server := apiserver.NewServer(":18999")

	log.Println("ProdSafe engine starting on :18999")
	if err := server.Start(); err != nil {
		log.Fatalf("engine failed to start: %v", err)
	}
}
