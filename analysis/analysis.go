// Package analysis provides statistical analysis tools for DataFrames.
package analysis

import (
	"fmt"
	"math"
	"sort"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
	"gonum.org/v1/gonum/stat"
)

// SummaryStats holds descriptive statistics for a single column.
type SummaryStats struct {
	Column   string
	Count    int
	Missing  int
	Mean     float64
	Median   float64
	Std      float64
	Variance float64
	Min      float64
	Max      float64
	Q1       float64
	Q3       float64
	IQR      float64
	Skewness float64
	Kurtosis float64
}

// AnalysisOption configures analysis operations.
type AnalysisOption func(*analysisConfig)

type analysisConfig struct {
	columns     []string
	alpha       float64
	percentiles []float64
}

// WithColumns limits analysis to specific columns.
func WithColumns(cols ...string) AnalysisOption {
	return func(c *analysisConfig) { c.columns = cols }
}

// WithAlpha sets the significance level (default 0.05).
func WithAlpha(alpha float64) AnalysisOption {
	return func(c *analysisConfig) { c.alpha = alpha }
}

func applyOpts(opts []AnalysisOption) *analysisConfig {
	cfg := &analysisConfig{alpha: 0.05}
	for _, o := range opts {
		o(cfg)
	}
	return cfg
}

// Summary computes descriptive statistics for all numeric columns.
func Summary(df *dataframe.DataFrame, opts ...AnalysisOption) ([]SummaryStats, error) {
	cfg := applyOpts(opts)
	names := numericColumns(df, cfg.columns)
	if len(names) == 0 {
		return nil, fmt.Errorf("no numeric columns found")
	}

	results := make([]SummaryStats, 0, len(names))
	for _, name := range names {
		s, err := SummaryColumn(df, name)
		if err != nil {
			return nil, err
		}
		results = append(results, *s)
	}
	return results, nil
}

// SummaryColumn computes descriptive statistics for a single column.
func SummaryColumn(df *dataframe.DataFrame, col string) (*SummaryStats, error) {
	s := df.Col(col)
	if s.Err != nil {
		return nil, fmt.Errorf("column %q: %w", col, s.Err)
	}

	vals := extractFloats(s)
	if len(vals) == 0 {
		return &SummaryStats{Column: col, Count: s.Len(), Missing: s.Len()}, nil
	}

	sort.Float64s(vals)
	n := len(vals)
	mean := stat.Mean(vals, nil)
	variance := stat.Variance(vals, nil)
	stddev := math.Sqrt(variance)

	return &SummaryStats{
		Column:   col,
		Count:    s.Len(),
		Missing:  s.Len() - n,
		Mean:     mean,
		Median:   percentile(vals, 0.5),
		Std:      stddev,
		Variance: variance,
		Min:      vals[0],
		Max:      vals[n-1],
		Q1:       percentile(vals, 0.25),
		Q3:       percentile(vals, 0.75),
		IQR:      percentile(vals, 0.75) - percentile(vals, 0.25),
		Skewness: stat.Skew(vals, nil),
		Kurtosis: stat.ExKurtosis(vals, nil),
	}, nil
}

// Describe returns a DataFrame of summary statistics (like pandas .describe()).
func Describe(df *dataframe.DataFrame, opts ...AnalysisOption) (*dataframe.DataFrame, error) {
	stats, err := Summary(df, opts...)
	if err != nil {
		return nil, err
	}

	columns := make([]string, len(stats))
	counts := make([]int, len(stats))
	means := make([]float64, len(stats))
	stds := make([]float64, len(stats))
	mins := make([]float64, len(stats))
	q1s := make([]float64, len(stats))
	medians := make([]float64, len(stats))
	q3s := make([]float64, len(stats))
	maxs := make([]float64, len(stats))

	for i, s := range stats {
		columns[i] = s.Column
		counts[i] = s.Count - s.Missing
		means[i] = s.Mean
		stds[i] = s.Std
		mins[i] = s.Min
		q1s[i] = s.Q1
		medians[i] = s.Median
		q3s[i] = s.Q3
		maxs[i] = s.Max
	}

	result := dataframe.New(
		series.New(columns, series.String, "column"),
		series.New(counts, series.Int, "count"),
		series.New(means, series.Float, "mean"),
		series.New(stds, series.Float, "std"),
		series.New(mins, series.Float, "min"),
		series.New(q1s, series.Float, "25%"),
		series.New(medians, series.Float, "50%"),
		series.New(q3s, series.Float, "75%"),
		series.New(maxs, series.Float, "max"),
	)
	return &result, nil
}

// ValueCounts returns frequency counts for a column.
func ValueCounts(df *dataframe.DataFrame, col string) (*dataframe.DataFrame, error) {
	s := df.Col(col)
	if s.Err != nil {
		return nil, fmt.Errorf("column %q: %w", col, s.Err)
	}

	counts := make(map[string]int)
	for i := 0; i < s.Len(); i++ {
		val := s.Val(i)
		str := fmt.Sprintf("%v", val)
		counts[str]++
	}

	values := make([]string, 0, len(counts))
	freqs := make([]int, 0, len(counts))
	for v, c := range counts {
		values = append(values, v)
		freqs = append(freqs, c)
	}

	// Sort by frequency descending
	sortPairs(values, freqs)

	result := dataframe.New(
		series.New(values, series.String, "value"),
		series.New(freqs, series.Int, "count"),
	)
	return &result, nil
}

// --- helpers ---

func numericColumns(df *dataframe.DataFrame, filter []string) []string {
	names := df.Names()
	var result []string
	allowed := make(map[string]bool, len(filter))
	for _, f := range filter {
		allowed[f] = true
	}

	for _, name := range names {
		if len(filter) > 0 && !allowed[name] {
			continue
		}
		col := df.Col(name)
		if col.Type() == series.Float || col.Type() == series.Int {
			result = append(result, name)
		}
	}
	return result
}

func extractFloats(s series.Series) []float64 {
	var vals []float64
	for i := 0; i < s.Len(); i++ {
		v := s.Val(i)
		if v == nil {
			continue
		}
		f, ok := toFloat(v)
		if ok && !math.IsNaN(f) {
			vals = append(vals, f)
		}
	}
	return vals
}

func toFloat(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case string:
		return 0, false
	default:
		return 0, false
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return math.NaN()
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	k := p * float64(len(sorted)-1)
	f := math.Floor(k)
	c := math.Ceil(k)
	if f == c {
		return sorted[int(k)]
	}
	return sorted[int(f)]*(c-k) + sorted[int(c)]*(k-f)
}

func sortPairs(values []string, freqs []int) {
	type pair struct {
		v string
		f int
	}
	pairs := make([]pair, len(values))
	for i := range values {
		pairs[i] = pair{values[i], freqs[i]}
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].f > pairs[j].f
	})
	for i, p := range pairs {
		values[i] = p.v
		freqs[i] = p.f
	}
}
