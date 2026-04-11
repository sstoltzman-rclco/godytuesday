package ml

import (
	"fmt"
	"math"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// ---- Standard Scaler ----

// standardScaler standardizes features by removing the mean and scaling to unit variance.
type standardScaler struct {
	means  map[string]float64
	stds   map[string]float64
	fitted bool
}

// NewStandardScaler returns a new StandardScaler Transformer.
// It standardizes each numeric column to have zero mean and unit variance.
func NewStandardScaler() Transformer {
	return &standardScaler{
		means: make(map[string]float64),
		stds:  make(map[string]float64),
	}
}

func (s *standardScaler) Name() string { return "StandardScaler" }

func (s *standardScaler) Fit(df dataframe.DataFrame) error {
	for _, name := range df.Names() {
		col := df.Col(name)
		if col.Type() != series.Float && col.Type() != series.Int {
			continue
		}
		vals := col.Float()
		mean := colMean(vals)
		std := colStd(vals, mean)
		s.means[name] = mean
		s.stds[name] = std
	}
	s.fitted = true
	return nil
}

func (s *standardScaler) Transform(df dataframe.DataFrame) (dataframe.DataFrame, error) {
	if !s.fitted {
		return dataframe.DataFrame{}, fmt.Errorf("ml: StandardScaler.Transform called before Fit")
	}
	cols := make([]series.Series, df.Ncol())
	for i, name := range df.Names() {
		col := df.Col(name)
		if col.Type() != series.Float && col.Type() != series.Int {
			cols[i] = col
			continue
		}
		mean, hasMean := s.means[name]
		std, hasStd := s.stds[name]
		if !hasMean || !hasStd {
			cols[i] = col
			continue
		}
		vals := col.Float()
		scaled := make([]float64, len(vals))
		for j, v := range vals {
			if std < 1e-10 {
				scaled[j] = 0.0
			} else {
				scaled[j] = (v - mean) / std
			}
		}
		cols[i] = series.New(scaled, series.Float, name)
	}
	result := dataframe.New(cols...)
	if result.Err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("ml: StandardScaler.Transform: %w", result.Err)
	}
	return result, nil
}

func (s *standardScaler) FitTransform(df dataframe.DataFrame) (dataframe.DataFrame, error) {
	if err := s.Fit(df); err != nil {
		return dataframe.DataFrame{}, err
	}
	return s.Transform(df)
}

// ---- MinMax Scaler ----

// minMaxScaler scales features to the range [0, 1] by default.
type minMaxScaler struct {
	mins   map[string]float64
	maxs   map[string]float64
	fitted bool
}

// NewMinMaxScaler returns a new MinMaxScaler Transformer.
// It scales each numeric column to [0, 1].
func NewMinMaxScaler() Transformer {
	return &minMaxScaler{
		mins: make(map[string]float64),
		maxs: make(map[string]float64),
	}
}

func (s *minMaxScaler) Name() string { return "MinMaxScaler" }

func (s *minMaxScaler) Fit(df dataframe.DataFrame) error {
	for _, name := range df.Names() {
		col := df.Col(name)
		if col.Type() != series.Float && col.Type() != series.Int {
			continue
		}
		vals := col.Float()
		mn, mx := colMinMax(vals)
		s.mins[name] = mn
		s.maxs[name] = mx
	}
	s.fitted = true
	return nil
}

func (s *minMaxScaler) Transform(df dataframe.DataFrame) (dataframe.DataFrame, error) {
	if !s.fitted {
		return dataframe.DataFrame{}, fmt.Errorf("ml: MinMaxScaler.Transform called before Fit")
	}
	cols := make([]series.Series, df.Ncol())
	for i, name := range df.Names() {
		col := df.Col(name)
		if col.Type() != series.Float && col.Type() != series.Int {
			cols[i] = col
			continue
		}
		mn, hasMn := s.mins[name]
		mx, hasMx := s.maxs[name]
		if !hasMn || !hasMx {
			cols[i] = col
			continue
		}
		vals := col.Float()
		scaled := make([]float64, len(vals))
		rng := mx - mn
		for j, v := range vals {
			if rng < 1e-10 {
				scaled[j] = 0.0
			} else {
				scaled[j] = (v - mn) / rng
			}
		}
		cols[i] = series.New(scaled, series.Float, name)
	}
	result := dataframe.New(cols...)
	if result.Err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("ml: MinMaxScaler.Transform: %w", result.Err)
	}
	return result, nil
}

func (s *minMaxScaler) FitTransform(df dataframe.DataFrame) (dataframe.DataFrame, error) {
	if err := s.Fit(df); err != nil {
		return dataframe.DataFrame{}, err
	}
	return s.Transform(df)
}

// ---- Numeric helpers ----

func colMean(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	return sum / float64(len(vals))
}

func colStd(vals []float64, mean float64) float64 {
	if len(vals) < 2 {
		return 0
	}
	variance := 0.0
	for _, v := range vals {
		d := v - mean
		variance += d * d
	}
	return math.Sqrt(variance / float64(len(vals)))
}

func colMinMax(vals []float64) (float64, float64) {
	if len(vals) == 0 {
		return 0, 0
	}
	mn, mx := vals[0], vals[0]
	for _, v := range vals[1:] {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	return mn, mx
}
