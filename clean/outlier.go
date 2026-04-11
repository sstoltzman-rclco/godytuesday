package clean

import (
	"fmt"
	"math"
	"sort"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// OutlierMethod specifies the outlier detection algorithm.
type OutlierMethod int

const (
	OutlierIQR          OutlierMethod = iota
	OutlierZScore
	OutlierModifiedZScore
)

// RemoveOutliers removes rows identified as outliers in the given column.
func RemoveOutliers(df *dataframe.DataFrame, col string, method OutlierMethod, opts ...CleanOption) (*dataframe.DataFrame, error) {
	cfg := applyOpts(opts)
	mask, err := detectOutliers(df, col, method, cfg.threshold)
	if err != nil {
		return nil, err
	}

	keepRows := make([]int, 0, df.Nrow())
	for i, isOutlier := range mask {
		if !isOutlier {
			keepRows = append(keepRows, i)
		}
	}

	result := df.Subset(keepRows)
	return &result, nil
}

// ClipOutliers clips values to detection bounds instead of removing rows.
func ClipOutliers(df *dataframe.DataFrame, col string, method OutlierMethod, opts ...CleanOption) (*dataframe.DataFrame, error) {
	cfg := applyOpts(opts)
	s := df.Col(col)
	if s.Err != nil {
		return nil, fmt.Errorf("column %q: %w", col, s.Err)
	}

	vals := extractFloats(s)
	if len(vals) == 0 {
		return df, nil
	}

	lower, upper := outlierBounds(vals, method, cfg.threshold)

	clipped := make([]float64, s.Len())
	for i := 0; i < s.Len(); i++ {
		f, ok := toFloat(s.Val(i))
		if !ok || math.IsNaN(f) {
			clipped[i] = math.NaN()
			continue
		}
		if f < lower {
			clipped[i] = lower
		} else if f > upper {
			clipped[i] = upper
		} else {
			clipped[i] = f
		}
	}

	result := df.Mutate(series.New(clipped, series.Float, col))
	return &result, nil
}

func detectOutliers(df *dataframe.DataFrame, col string, method OutlierMethod, threshold float64) ([]bool, error) {
	s := df.Col(col)
	if s.Err != nil {
		return nil, fmt.Errorf("column %q: %w", col, s.Err)
	}

	vals := extractFloats(s)
	if len(vals) == 0 {
		return make([]bool, df.Nrow()), nil
	}

	lower, upper := outlierBounds(vals, method, threshold)

	mask := make([]bool, df.Nrow())
	for i := 0; i < s.Len(); i++ {
		f, ok := toFloat(s.Val(i))
		if !ok || math.IsNaN(f) {
			continue
		}
		mask[i] = f < lower || f > upper
	}
	return mask, nil
}

func outlierBounds(vals []float64, method OutlierMethod, threshold float64) (lower, upper float64) {
	sorted := make([]float64, len(vals))
	copy(sorted, vals)
	sort.Float64s(sorted)

	switch method {
	case OutlierIQR:
		q1 := quantile(sorted, 0.25)
		q3 := quantile(sorted, 0.75)
		iqr := q3 - q1
		return q1 - threshold*iqr, q3 + threshold*iqr
	case OutlierZScore:
		m := mean(vals)
		s := stddev(vals)
		if s == 0 {
			return m, m
		}
		return m - threshold*s, m + threshold*s
	case OutlierModifiedZScore:
		med := medianSorted(sorted)
		mad := medianAbsDeviation(vals, med)
		if mad == 0 {
			return med, med
		}
		return med - threshold*mad*1.4826, med + threshold*mad*1.4826
	default:
		return math.Inf(-1), math.Inf(1)
	}
}

func medianAbsDeviation(vals []float64, median float64) float64 {
	devs := make([]float64, len(vals))
	for i, v := range vals {
		devs[i] = math.Abs(v - median)
	}
	sort.Float64s(devs)
	return medianSorted(devs)
}
