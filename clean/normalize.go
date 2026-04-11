package clean

import (
	"math"
	"sort"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// NormalizeMethod specifies the normalization strategy.
type NormalizeMethod int

const (
	NormMinMax NormalizeMethod = iota
	NormZScore
	NormRobust
)

// ScalerParams holds per-column normalization parameters.
type ScalerParams struct {
	Min, Max, Mean, Std, Median, IQR float64
}

// Scaler stores normalization parameters for applying to new data.
type Scaler struct {
	Method NormalizeMethod
	Params map[string]ScalerParams
}

// Normalize scales numeric columns. Returns transformed DataFrame and reusable Scaler.
func Normalize(df *dataframe.DataFrame, method NormalizeMethod, opts ...CleanOption) (*dataframe.DataFrame, *Scaler, error) {
	cfg := applyOpts(opts)
	cols := numericCols(df, cfg.columns)

	scaler := &Scaler{
		Method: method,
		Params: make(map[string]ScalerParams),
	}

	result := *df
	for _, col := range cols {
		s := df.Col(col)
		vals := extractFloats(s)
		if len(vals) == 0 {
			continue
		}

		sorted := make([]float64, len(vals))
		copy(sorted, vals)
		sort.Float64s(sorted)

		params := ScalerParams{
			Min:    sorted[0],
			Max:    sorted[len(sorted)-1],
			Mean:   mean(vals),
			Std:    stddev(vals),
			Median: medianSorted(sorted),
			IQR:    quantile(sorted, 0.75) - quantile(sorted, 0.25),
		}
		scaler.Params[col] = params

		transformed := make([]float64, s.Len())
		for i := 0; i < s.Len(); i++ {
			f, ok := toFloat(s.Val(i))
			if !ok || math.IsNaN(f) {
				transformed[i] = math.NaN()
				continue
			}
			transformed[i] = applyScale(f, method, params)
		}

		result = result.Mutate(series.New(transformed, series.Float, col))
	}

	return &result, scaler, nil
}

// Transform applies the scaler to new data.
func (sc *Scaler) Transform(df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
	result := *df
	for col, params := range sc.Params {
		s := df.Col(col)
		if s.Err != nil {
			continue
		}
		transformed := make([]float64, s.Len())
		for i := 0; i < s.Len(); i++ {
			f, ok := toFloat(s.Val(i))
			if !ok || math.IsNaN(f) {
				transformed[i] = math.NaN()
				continue
			}
			transformed[i] = applyScale(f, sc.Method, params)
		}
		result = result.Mutate(series.New(transformed, series.Float, col))
	}
	return &result, nil
}

// InverseTransform reverses the scaling.
func (sc *Scaler) InverseTransform(df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
	result := *df
	for col, params := range sc.Params {
		s := df.Col(col)
		if s.Err != nil {
			continue
		}
		inverse := make([]float64, s.Len())
		for i := 0; i < s.Len(); i++ {
			f, ok := toFloat(s.Val(i))
			if !ok || math.IsNaN(f) {
				inverse[i] = math.NaN()
				continue
			}
			inverse[i] = invertScale(f, sc.Method, params)
		}
		result = result.Mutate(series.New(inverse, series.Float, col))
	}
	return &result, nil
}

func applyScale(v float64, method NormalizeMethod, p ScalerParams) float64 {
	switch method {
	case NormMinMax:
		r := p.Max - p.Min
		if r == 0 {
			return 0
		}
		return (v - p.Min) / r
	case NormZScore:
		if p.Std == 0 {
			return 0
		}
		return (v - p.Mean) / p.Std
	case NormRobust:
		if p.IQR == 0 {
			return 0
		}
		return (v - p.Median) / p.IQR
	default:
		return v
	}
}

func invertScale(v float64, method NormalizeMethod, p ScalerParams) float64 {
	switch method {
	case NormMinMax:
		return v*(p.Max-p.Min) + p.Min
	case NormZScore:
		return v*p.Std + p.Mean
	case NormRobust:
		return v*p.IQR + p.Median
	default:
		return v
	}
}

func numericCols(df *dataframe.DataFrame, filter []string) []string {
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
		if f, ok := toFloat(s.Val(i)); ok && !math.IsNaN(f) {
			vals = append(vals, f)
		}
	}
	return vals
}

func mean(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	return sum / float64(len(vals))
}

func stddev(vals []float64) float64 {
	if len(vals) < 2 {
		return 0
	}
	m := mean(vals)
	sum := 0.0
	for _, v := range vals {
		sum += (v - m) * (v - m)
	}
	return math.Sqrt(sum / float64(len(vals)-1))
}

func medianSorted(sorted []float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n%2 == 0 {
		return (sorted[n/2-1] + sorted[n/2]) / 2
	}
	return sorted[n/2]
}

func quantile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	k := p * float64(len(sorted)-1)
	f := math.Floor(k)
	c := math.Ceil(k)
	if f == c {
		return sorted[int(k)]
	}
	return sorted[int(f)]*(c-k) + sorted[int(c)]*(k-f)
}
