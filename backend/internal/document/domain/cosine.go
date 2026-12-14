package domain

import (
	"errors"
	"math"
)

var ErrDimensionMismatch = errors.New("vectors have different dimensions")

// CosineSimilarity returns how similar a and b are:
//
//   - 1: same direction (most similar)
//   - 0: orthogonal (unrelated)
//   - -1: opposite direction (least similar)
//
// It returns 0 if one of the vectors is a zero vector.
// It returns ErrDimensionMismatch if the vectors have different lengths.
func CosineSimilarity(a, b []float32) (float32, error) {
	if len(a) != len(b) {
		return 0, ErrDimensionMismatch
	}

	var dotProduct, normA, normB float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dotProduct += x * y
		normA += x * x
		normB += y * y
	}

	if normA == 0 || normB == 0 {
		return 0, nil
	}

	return float32(dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))), nil
}
