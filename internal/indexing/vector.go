package indexing

import (
	"math"
	"sort"
)

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0.0
	}
	var dot, normA, normB float64
	for i := 0; i < len(a); i++ {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0.0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func topKDocs(scores []struct {
	doc   Document
	score float64
}, k int) []Document {
	if k > len(scores) {
		k = len(scores)
	}

	// sort descending by score
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score
	})

	result := make([]Document, k)
	for i := 0; i < k; i++ {
		result[i] = scores[i].doc
	}
	return result
}
