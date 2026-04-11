// Package clean provides data cleaning and transformation tools for DataFrames.
package clean

import (
	"fmt"
	"math"
	"sort"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// FillStrategy specifies how to fill missing values.
type FillStrategy int

const (
	FillMean FillStrategy = iota
	FillMedian
	FillMode
	FillForward
	FillBackward
	FillConstant
)

// CleanOption configures cleaning operations.
type CleanOption func(*cleanConfig)

type cleanConfig struct {
	columns   []string
	threshold float64
	fillValue interface{}
}

// WithColumns limits cleaning to specific columns.
func WithColumns(cols ...string) CleanOption {
	return func(c *cleanConfig) { c.columns = cols }
}

// WithThreshold sets the threshold for outlier detection.
func WithThreshold(t float64) CleanOption {
	return func(c *cleanConfig) { c.threshold = t }
}

// WithFillValue sets the constant value for FillConstant strategy.
func WithFillValue(v interface{}) CleanOption {
	return func(c *cleanConfig) { c.fillValue = v }
}

func applyOpts(opts []CleanOption) *cleanConfig {
	cfg := &cleanConfig{threshold: 1.5}
	for _, o := range opts {
		o(cfg)
	}
	return cfg
}

// MissingReport returns a DataFrame with missing value statistics per column.
func MissingReport(df *dataframe.DataFrame) *dataframe.DataFrame {
	names := df.Names()
	cols := make([]string, len(names))
	missingCounts := make([]int, len(names))
	missingPcts := make([]float64, len(names))
	types := make([]string, len(names))

	for i, name := range names {
		col := df.Col(name)
		cols[i] = name
		missing := countMissing(col)
		missingCounts[i] = missing
		if col.Len() > 0 {
			missingPcts[i] = float64(missing) / float64(col.Len()) * 100
		}
		types[i] = fmt.Sprintf("%v", col.Type())
	}

	result := dataframe.New(
		series.New(cols, series.String, "column"),
		series.New(missingCounts, series.Int, "missing_count"),
		series.New(missingPcts, series.Float, "missing_pct"),
		series.New(types, series.String, "type"),
	)
	return &result
}

// DropNA removes rows containing any missing/NaN values.
func DropNA(df *dataframe.DataFrame, opts ...CleanOption) *dataframe.DataFrame {
	cfg := applyOpts(opts)
	cols := targetColumns(df, cfg.columns)

	keepRows := make([]int, 0, df.Nrow())
	for i := 0; i < df.Nrow(); i++ {
		hasMissing := false
		for _, col := range cols {
			s := df.Col(col)
			v := s.Val(i)
			if isMissing(v, s.Type()) {
				hasMissing = true
				break
			}
		}
		if !hasMissing {
			keepRows = append(keepRows, i)
		}
	}

	result := df.Subset(keepRows)
	return &result
}

// FillNA fills missing values using the specified strategy.
func FillNA(df *dataframe.DataFrame, strategy FillStrategy, opts ...CleanOption) (*dataframe.DataFrame, error) {
	cfg := applyOpts(opts)
	cols := targetColumns(df, cfg.columns)

	result := *df
	for _, col := range cols {
		s := df.Col(col)
		if s.Type() != series.Float && s.Type() != series.Int {
			continue
		}
		filled, err := fillSeries(s, strategy, cfg)
		if err != nil {
			return nil, fmt.Errorf("filling column %q: %w", col, err)
		}
		result = result.Mutate(filled)
	}
	return &result, nil
}

// Deduplicate removes duplicate rows.
func Deduplicate(df *dataframe.DataFrame, opts ...CleanOption) *dataframe.DataFrame {
	seen := make(map[string]bool)
	keepRows := make([]int, 0, df.Nrow())

	for i := 0; i < df.Nrow(); i++ {
		key := ""
		for _, name := range df.Names() {
			key += fmt.Sprintf("%v|", df.Col(name).Val(i))
		}
		if !seen[key] {
			seen[key] = true
			keepRows = append(keepRows, i)
		}
	}

	result := df.Subset(keepRows)
	return &result
}

// --- helpers ---

func countMissing(s series.Series) int {
	count := 0
	for i := 0; i < s.Len(); i++ {
		if isMissing(s.Val(i), s.Type()) {
			count++
		}
	}
	return count
}

func isMissing(v interface{}, t series.Type) bool {
	if v == nil {
		return true
	}
	if t == series.Float {
		f, ok := v.(float64)
		return ok && math.IsNaN(f)
	}
	if t == series.String {
		s, ok := v.(string)
		return ok && (s == "" || s == "NaN" || s == "NA" || s == "null")
	}
	return false
}

func targetColumns(df *dataframe.DataFrame, filter []string) []string {
	if len(filter) > 0 {
		return filter
	}
	return df.Names()
}

func fillSeries(s series.Series, strategy FillStrategy, cfg *cleanConfig) (series.Series, error) {
	vals := make([]interface{}, s.Len())
	for i := 0; i < s.Len(); i++ {
		vals[i] = s.Val(i)
	}

	var fillVal float64
	switch strategy {
	case FillMean:
		fillVal = seriesMean(s)
	case FillMedian:
		fillVal = seriesMedian(s)
	case FillConstant:
		if cfg.fillValue == nil {
			return s, fmt.Errorf("FillConstant requires WithFillValue")
		}
		f, ok := cfg.fillValue.(float64)
		if !ok {
			return s, fmt.Errorf("fill value must be float64 for numeric columns")
		}
		fillVal = f
	case FillForward:
		return fillForward(s), nil
	case FillBackward:
		return fillBackward(s), nil
	default:
		return s, fmt.Errorf("unsupported fill strategy")
	}

	for i := range vals {
		if isMissing(vals[i], s.Type()) {
			vals[i] = fillVal
		}
	}
	return series.New(vals, s.Type(), s.Name), nil
}

func seriesMean(s series.Series) float64 {
	sum, count := 0.0, 0
	for i := 0; i < s.Len(); i++ {
		v := s.Val(i)
		if f, ok := toFloat(v); ok && !math.IsNaN(f) {
			sum += f
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func seriesMedian(s series.Series) float64 {
	var vals []float64
	for i := 0; i < s.Len(); i++ {
		if f, ok := toFloat(s.Val(i)); ok && !math.IsNaN(f) {
			vals = append(vals, f)
		}
	}
	if len(vals) == 0 {
		return 0
	}
	sort.Float64s(vals)
	mid := len(vals) / 2
	if len(vals)%2 == 0 {
		return (vals[mid-1] + vals[mid]) / 2
	}
	return vals[mid]
}

func toFloat(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	default:
		return 0, false
	}
}

func fillForward(s series.Series) series.Series {
	vals := make([]interface{}, s.Len())
	var last interface{}
	for i := 0; i < s.Len(); i++ {
		v := s.Val(i)
		if isMissing(v, s.Type()) {
			vals[i] = last
		} else {
			vals[i] = v
			last = v
		}
	}
	return series.New(vals, s.Type(), s.Name)
}

func fillBackward(s series.Series) series.Series {
	vals := make([]interface{}, s.Len())
	var last interface{}
	for i := s.Len() - 1; i >= 0; i-- {
		v := s.Val(i)
		if isMissing(v, s.Type()) {
			vals[i] = last
		} else {
			vals[i] = v
			last = v
		}
	}
	return series.New(vals, s.Type(), s.Name)
}
