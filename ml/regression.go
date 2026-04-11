package ml

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

// RegressionResult holds the fitted parameters of a linear regression model.
type RegressionResult struct {
	Coefficients []float64
	Intercept    float64
	RSquared     float64
}

// linearRegression implements ordinary least squares linear regression.
type linearRegression struct {
	result  *RegressionResult
	nFitted int
}

// NewLinearRegression returns a new ordinary least-squares linear regression Model.
// The intercept is included automatically (a column of ones is prepended).
func NewLinearRegression() Model {
	return &linearRegression{}
}

func (lr *linearRegression) Name() string { return "LinearRegression" }

// Fit trains the model using the closed-form OLS solution:
//
//	beta = (X^T X)^{-1} X^T y
//
// An intercept term is added by prepending a column of ones to X.
func (lr *linearRegression) Fit(X, y *mat.Dense) error {
	nSamples, nFeatures := X.Dims()
	yRows, yCols := y.Dims()
	if yRows != nSamples || yCols != 1 {
		return fmt.Errorf("ml: LinearRegression.Fit: y must be (%d,1), got (%d,%d)", nSamples, yRows, yCols)
	}

	// Augment X with intercept column (ones)
	augData := make([]float64, nSamples*(nFeatures+1))
	for i := 0; i < nSamples; i++ {
		augData[i*(nFeatures+1)] = 1.0
		for j := 0; j < nFeatures; j++ {
			augData[i*(nFeatures+1)+j+1] = X.At(i, j)
		}
	}
	Xaug := mat.NewDense(nSamples, nFeatures+1, augData)

	// Compute X^T X
	XtX := mat.NewDense(nFeatures+1, nFeatures+1, nil)
	XtX.Mul(Xaug.T(), Xaug)

	// Compute X^T y
	Xty := mat.NewDense(nFeatures+1, 1, nil)
	Xty.Mul(Xaug.T(), y)

	// Solve (X^T X) beta = X^T y
	var XtXInv mat.Dense
	if err := XtXInv.Inverse(XtX); err != nil {
		return fmt.Errorf("ml: LinearRegression.Fit: matrix inversion failed (singular matrix?): %w", err)
	}

	beta := mat.NewDense(nFeatures+1, 1, nil)
	beta.Mul(&XtXInv, Xty)

	// Extract intercept and coefficients
	intercept := beta.At(0, 0)
	coeffs := make([]float64, nFeatures)
	for j := 0; j < nFeatures; j++ {
		coeffs[j] = beta.At(j+1, 0)
	}

	// Compute R^2
	ySlice := MatToSlice(y)
	rSq := computeRSquared(Xaug, ySlice, beta)

	lr.result = &RegressionResult{
		Coefficients: coeffs,
		Intercept:    intercept,
		RSquared:     rSq,
	}
	lr.nFitted = nFeatures
	return nil
}

// Predict computes predictions for X using the fitted coefficients.
func (lr *linearRegression) Predict(X *mat.Dense) ([]float64, error) {
	if lr.result == nil {
		return nil, fmt.Errorf("ml: LinearRegression.Predict called before Fit")
	}
	nSamples, nFeatures := X.Dims()
	if nFeatures != lr.nFitted {
		return nil, fmt.Errorf("ml: LinearRegression.Predict: expected %d features, got %d", lr.nFitted, nFeatures)
	}

	preds := make([]float64, nSamples)
	for i := 0; i < nSamples; i++ {
		v := lr.result.Intercept
		for j := 0; j < nFeatures; j++ {
			v += X.At(i, j) * lr.result.Coefficients[j]
		}
		preds[i] = v
	}
	return preds, nil
}

// Coefficients extracts the RegressionResult from a fitted linear regression Model.
// Returns an error if the model hasn't been fit or is not a linear regression.
func Coefficients(m Model) (*RegressionResult, error) {
	lr, ok := m.(*linearRegression)
	if !ok {
		return nil, fmt.Errorf("ml: Coefficients: model is not a LinearRegression (got %T)", m)
	}
	if lr.result == nil {
		return nil, fmt.Errorf("ml: Coefficients: model has not been fitted")
	}
	return lr.result, nil
}

// computeRSquared calculates the coefficient of determination R^2.
func computeRSquared(Xaug *mat.Dense, y []float64, beta *mat.Dense) float64 {
	n := len(y)
	// Mean of y
	mean := 0.0
	for _, v := range y {
		mean += v
	}
	mean /= float64(n)

	// Total sum of squares
	ssTot := 0.0
	for _, v := range y {
		d := v - mean
		ssTot += d * d
	}
	if math.Abs(ssTot) < 1e-12 {
		return 1.0
	}

	// Residual sum of squares
	ssRes := 0.0
	nCols, _ := beta.Dims()
	for i := 0; i < n; i++ {
		pred := 0.0
		for j := 0; j < nCols; j++ {
			pred += Xaug.At(i, j) * beta.At(j, 0)
		}
		d := y[i] - pred
		ssRes += d * d
	}

	return 1.0 - ssRes/ssTot
}
