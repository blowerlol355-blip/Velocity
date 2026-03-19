package engine

import (
	"context"
	"sort"
	"strings"
	"sync"
	"velocity/internal/storage"

	"golang.org/x/sync/errgroup"
)

type Engine struct {
	store       *storage.KVStore
	indexMutex  sync.RWMutex
	textIndex   map[string][]string
	vectorIndex map[string][]float32
}

func NewEngine(store *storage.KVStore) *Engine {
	return &Engine{
		store:       store,
		textIndex:   make(map[string][]string),
		vectorIndex: make(map[string][]float32),
	}
}

func (e *Engine) AddDocument(ctx context.Context, doc Document) error {
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		select {
		case <-gCtx.Done():
			return gCtx.Err()
		default:
			return e.store.Put("doc:"+doc.ID, doc)
		}
	})

	g.Go(func() error {
		tokens := tokenize(doc.Content + " " + doc.Title)
		e.indexMutex.Lock()
		defer e.indexMutex.Unlock()
		for _, token := range tokens {
			e.textIndex[token] = append(e.textIndex[token], doc.ID)
		}
		return nil
	})

	g.Go(func() error {
		if len(doc.Vector) > 0 {
			e.indexMutex.Lock()
			e.vectorIndex[doc.ID] = doc.Vector
			e.indexMutex.Unlock()
		}
		return nil
	})

	return g.Wait()
}

func (e *Engine) Search(query string, queryVector []float32) []QueryResult {
	tokens := tokenize(query)
	e.indexMutex.RLock()
	defer e.indexMutex.RUnlock()

	scores := make(map[string]float32)

	// 1. Full-Text Search Score (BM25-lite)
	for _, token := range tokens {
		if docIDs, ok := e.textIndex[token]; ok {
			for _, id := range docIDs {
				scores[id] += 1.0
			}
		}
	}

	// 2. Vector Search Score (Cosine Similarity)
	if len(queryVector) > 0 {
		for id, docVector := range e.vectorIndex {
			vScore := CosineSimilarity(queryVector, docVector)
			// Hybrid weight: 30% text, 70% vector
			scores[id] = (scores[id] * 0.3) + (vScore * 0.7)
		}
	}

	var results []QueryResult
	for id, score := range scores {
		results = append(results, QueryResult{DocID: id, Score: score})
	}

	// Sort results by score descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// Limit to top 10 for performance
	if len(results) > 10 {
		results = results[:10]
	}

	return results
}

func tokenize(text string) []string {
	words := strings.Fields(strings.ToLower(text))
	var clean []string
	for _, w := range words {
		w = strings.TrimFunc(w, func(r rune) bool {
			return r < 'a' || r > 'z'
		})
		if w != "" {
			clean = append(clean, w)
		}
	}
	return clean
}

func (e *Engine) GetDocument(id string) (Document, error) {
	var doc Document
	err := e.store.Get("doc:"+id, &doc)
	return doc, err
}
