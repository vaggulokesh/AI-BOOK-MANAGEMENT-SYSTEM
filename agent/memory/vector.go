package memory

import (
	"context"
	"fmt"
	"math"
	"sort"
	"sync"
)

type Document struct {
	ID        string                 `json:"id"`
	Text      string                 `json:"text"`
	Vector    []float64              `json:"vector"`
	Metadata  map[string]interface{} `json:"metadata"`
}

type SearchResult struct {
	Document Document `json:"document"`
	Score    float64  `json:"score"`
}

type VectorMemoryStore struct {
	mu        sync.RWMutex
	documents map[string]Document
}

func NewVectorMemoryStore() *VectorMemoryStore {
	return &VectorMemoryStore{
		documents: make(map[string]Document),
	}
}

func (v *VectorMemoryStore) Upsert(ctx context.Context, doc Document) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if len(doc.Vector) == 0 {
		return fmt.Errorf("document vector cannot be empty")
	}

	v.documents[doc.ID] = doc
	return nil
}

func (v *VectorMemoryStore) Search(ctx context.Context, queryVector []float64, topK int) ([]SearchResult, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()

	if len(v.documents) == 0 {
		return []SearchResult{}, nil
	}

	var results []SearchResult
	for _, doc := range v.documents {
		similarity, err := cosineSimilarity(queryVector, doc.Vector)
		if err != nil {
			continue
		}
		results = append(results, SearchResult{
			Document: doc,
			Score:    similarity,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > topK {
		results = results[:topK]
	}

	return results, nil
}

func cosineSimilarity(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("vector dimensions mismatch: %d vs %d", len(a), len(b))
	}

	var dot, normA, normB float64
	for i := 0; i < len(a); i++ {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0, nil
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}