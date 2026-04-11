package analysis

import (
	"fmt"
	"math"
	"sort"

	"github.com/go-gota/gota/dataframe"
	"gonum.org/v1/gonum/mat"
	"gonum.org/v1/gonum/stat"
)

// CorrelationMethod specifies the correlation algorithm.
type CorrelationMethod int

const (
	Pearson CorrelationMethod = iota
	Spearman
	Kendall
)

// CorrelationMatrix holds a pairwise correlation result.
type CorrelationMatrix struct {
	Columns []string
	Matrix  *mat.Dense
	Method  CorrelationMethod
}

// Correlation computes pairwise correlation matrix for numeric columns.
func Correlation(df *dataframe.DataFrame, method CorrelationMethod, opts ...AnalysisOption) (*CorrelationMatrix, error) {
	cfg := applyOpts(opts)
	cols := numericColumns(df, cfg.columns)
	if len(cols) < 2 {
		return nil, fmt.Errorf("need at least 2 numeric columns, got %d", len(cols))
	}

	n := len(cols)
	data := make([][]float64, n)
	for i, col := range cols {
		data[i] = extractFloats(df.Col(col))
	}

	m := mat.NewDense(n, n, nil)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if i == j {
				m.Set(i, j, 1.0)
				continue
			}
			if j < i {
				m.Set(i, j, m.At(j, i))
				continue
			}

			a, b := alignPairs(data[i], data[j])
			if len(a) < 2 {
				m.Set(i, j, math.NaN())
				continue
			}

			var corr float64
			switch method {
			case Pearson:
				corr = stat.Correlation(a, b, nil)
			case Spearman:
				corr = spearmanCorr(a, b)
			case Kendall:
				corr = kendallCorr(a, b)
			}
			m.Set(i, j, corr)
		}
	}

	return &CorrelationMatrix{
		Columns: cols,
		Matrix:  m,
		Method:  method,
	}, nil
}

// Get returns the correlation between two columns by name.
func (cm *CorrelationMatrix) Get(col1, col2 string) (float64, error) {
	i, j := -1, -1
	for k, c := range cm.Columns {
		if c == col1 {
			i = k
		}
		if c == col2 {
			j = k
		}
	}
	if i == -1 || j == -1 {
		return 0, fmt.Errorf("column not found")
	}
	return cm.Matrix.At(i, j), nil
}

func alignPairs(a, b []float64) ([]float64, []float64) {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	return a[:n], b[:n]
}

func spearmanCorr(x, y []float64) float64 {
	rx := ranks(x)
	ry := ranks(y)
	return stat.Correlation(rx, ry, nil)
}

func ranks(data []float64) []float64 {
	type indexedVal struct {
		val float64
		idx int
	}
	iv := make([]indexedVal, len(data))
	for i, v := range data {
		iv[i] = indexedVal{v, i}
	}
	sort.Slice(iv, func(i, j int) bool { return iv[i].val < iv[j].val })

	r := make([]float64, len(data))
	for i := 0; i < len(iv); {
		j := i + 1
		for j < len(iv) && iv[j].val == iv[i].val {
			j++
		}
		avgRank := float64(i+j-1) / 2.0
		for k := i; k < j; k++ {
			r[iv[k].idx] = avgRank + 1
		}
		i = j
	}
	return r
}

func kendallCorr(x, y []float64) float64 {
	n := len(x)
	if n < 2 {
		return math.NaN()
	}
	concordant, discordant := 0, 0
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dx := x[i] - x[j]
			dy := y[i] - y[j]
			if dx*dy > 0 {
				concordant++
			} else if dx*dy < 0 {
				discordant++
			}
		}
	}
	total := n * (n - 1) / 2
	if total == 0 {
		return math.NaN()
	}
	return float64(concordant-discordant) / float64(total)
}
