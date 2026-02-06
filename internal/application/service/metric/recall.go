package metric

import (
	"github.com/Tencent/OLD-MONKEY/internal/types"
)

// RecallMetric calculates recall for retrieval evaluation
type RecallMetric struct{}

// NewRecallMetric creates a new RecallMetric instance
func NewRecallMetric() *RecallMetric {
	return &RecallMetric{}
}

// Compute calculates the recall score
func (r *RecallMetric) Compute(metricInput *types.MetricInput) float64 {
	// Get ground truth and predicted IDs
	gts := metricInput.RetrievalGT
	ids := metricInput.RetrievalIDs

	if len(gts) == 0 {
		return 0.0
	}
	if len(ids) == 0 {
		return 0.0
	}

	// Recall is computed as the average per-ground-truth-set recall:
	// for each ground truth set, recall_i = hits_in_set / |set|,
	// then return mean(recall_i).
	gtSets := SliceMap(gts, ToSet)
	avg := Fold(gtSets, 0.0, func(a float64, b map[int]struct{}) float64 {
		if len(b) == 0 {
			return a
		}
		return a + float64(Hit(ids, b))/float64(len(b))
	})

	return avg / float64(len(gtSets))
}
