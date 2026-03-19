package embedder

import (
	"errors"
	"math/rand"
)

// Embedder uses ONNX runtime to generate embeddings.
// For this scale, we'll implement a Mock that simulates the 384-dim vectors 
// of all-MiniLM-L6-v2 until the ONNX environment is fully provisioned.
type Embedder struct {
	Enabled bool
}

func NewEmbedder() *Embedder {
	return &Embedder{Enabled: true}
}

func (e *Embedder) Compute(text string) ([]float32, error) {
	if !e.Enabled {
		return nil, errors.New("embedder disabled")
	}
	
	// Simulation of all-MiniLM-L6-v2 (384 dimensions)
	// In a real scenario, we use onnxruntime-go here
	vec := make([]float32, 384)
	seed := int64(0)
	for _, r := range text {
		seed += int64(r)
	}
	rng := rand.New(rand.NewSource(seed))
	
	for i := 0; i < 384; i++ {
		vec[i] = rng.Float32()*2 - 1
	}
	
	return vec, nil
}
