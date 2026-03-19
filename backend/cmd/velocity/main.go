package main

import (
	"log"
	"velocity/internal/api"
	"velocity/internal/embedder"
	"velocity/internal/engine"
	"velocity/internal/storage"
)

func main() {
	log.Println("Starting Velocity Search Engine...")

	// Initialize BadgerDB
	store, err := storage.NewKVStore("./data/badger")
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	defer store.Close()

	// Initialize Core Engine
	eng := engine.NewEngine(store)

	// Initialize Embedder (ONNX)
	emb := embedder.NewEmbedder()

	// Initialize API Server
	server := api.NewServer(eng, emb)

	log.Println("Velocity listening on :8080")
	if err := server.Start(":8080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
