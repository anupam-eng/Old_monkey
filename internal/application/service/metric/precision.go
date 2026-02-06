package metric

import (
	"github.com/Tencent/OLD-MONKEY/internal/types"
)

// PrecisionMetric calculates precision for retrieval evaluation
type PrecisionMetric struct{}

// NewPrecisionMetric creates a new PrecisionMetric instance
func NewPrecisionMetric() *PrecisionMetric {
	return &PrecisionMetric{}
}

// Compute calculates the precision score
func (r *PrecisionMetric) Compute(metricInput *types.MetricInput) float64 {
	// Get ground truth and predicted IDs
	gts := metricInput.RetrievalGT
	ids := metricInput.RetrievalIDs

	if len(gts) == 0 {
		return 0.0
	}
	if len(ids) == 0 {
		return 0.0
	}

	// Precision is computed as the average fraction of retrieved docs that
	// are relevant for each ground-truth set.
	gtSets := SliceMap(gts, ToSet)
	avg := Fold(gtSets, 0.0, func(a float64, b map[int]struct{}) float64 {
		return a + float64(Hit(ids, b))/float64(len(ids))
	})

	return avg / float64(len(gtSets))
}
