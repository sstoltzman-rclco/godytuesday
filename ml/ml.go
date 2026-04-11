// Package ml provides machine learning algorithms for use with gota DataFrames.
// It includes regression, classification, clustering, dimensionality reduction,
// preprocessing, and evaluation utilities.
package ml

import (
	"fmt"
	"math"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
	"gonum.org/v1/gonum/mat"
)

// Model is the base interface for all supervised learning models.
type Model interface {
	// Fit trains the model on the given feature matrix X and target vector y.
	Fit(X, y *mat.Dense) error
	// Predict generates predictions for the given feature matrix X.
	Predict(X *mat.Dense) ([]float64, error)
	// Name returns the model's name.
	Name() string
}

// Classifier extends Model with probabilistic prediction and class labels.
type Classifier interface {
	Model
	// PredictProba returns class probabilities for each sample in X.
	// The result has shape (nSamples, nClasses).
	PredictProba(X *mat.Dense) ([][]float64, error)
	// Classes returns the unique class labels seen during Fit.
	Classes() []float64
}

// Transformer transforms features, optionally fitting parameters first.
type Transformer interface {
	// Fit computes transformation parameters from the DataFrame.
	Fit(df dataframe.DataFrame) error
	// Transform applies the fitted transformation to a DataFrame.
	Transform(df dataframe.DataFrame) (dataframe.DataFrame, error)
	// FitTransform fits and then transforms in one step.
	FitTransform(df dataframe.DataFrame) (dataframe.DataFrame, error)
	// Name returns the transformer's name.
	Name() string
}

// DataFrameToMat converts a gota DataFrame (all numeric columns) to a gonum mat.Dense.
// Columns are used in their natural order.
func DataFrameToMat(df dataframe.DataFrame) (*mat.Dense, error) {
	nRows := df.Nrow()
	nCols := df.Ncol()
	if nRows == 0 || nCols == 0 {
		return nil, fmt.Errorf("ml: DataFrame has no data (%d rows, %d cols)", nRows, nCols)
	}

	data := make([]float64, nRows*nCols)
	for j := 0; j < nCols; j++ {
		col := df.Col(df.Names()[j])
		if col.Type() != series.Float && col.Type() != series.Int {
			return nil, fmt.Errorf("ml: column %q is not numeric (type %s)", df.Names()[j], col.Type())
		}
		vals := col.Float()
		for i, v := range vals {
			data[i*nCols+j] = v
		}
	}
	return mat.NewDense(nRows, nCols, data), nil
}

// VecToMat converts a gota Series to a (n,1) mat.Dense column vector.
func VecToMat(s series.Series) (*mat.Dense, error) {
	if s.Type() != series.Float && s.Type() != series.Int {
		return nil, fmt.Errorf("ml: series %q is not numeric", s.Name)
	}
	vals := s.Float()
	data := make([]float64, len(vals))
	copy(data, vals)
	return mat.NewDense(len(vals), 1, data), nil
}

// MatToSlice extracts a column vector (n,1) mat.Dense to []float64.
func MatToSlice(m *mat.Dense) []float64 {
	r, _ := m.Dims()
	out := make([]float64, r)
	for i := 0; i < r; i++ {
		out[i] = m.At(i, 0)
	}
	return out
}

// euclideanDistance computes the Euclidean distance between two row vectors.
func euclideanDistance(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		d := a[i] - b[i]
		sum += d * d
	}
	return math.Sqrt(sum)
}

// rowAt extracts row i from a mat.Dense as a []float64.
func rowAt(m *mat.Dense, i int) []float64 {
	_, cols := m.Dims()
	row := make([]float64, cols)
	for j := 0; j < cols; j++ {
		row[j] = m.At(i, j)
	}
	return row
}
