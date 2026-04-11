package ml

import (
	"fmt"
	"math/rand"

	"github.com/go-gota/gota/dataframe"
	"gonum.org/v1/gonum/mat"
)

// SplitResult holds the four arrays produced by TrainTestSplit.
type SplitResult struct {
	XTrain *mat.Dense
	XTest  *mat.Dense
	YTrain []float64
	YTest  []float64
}

// splitOptions holds configuration for TrainTestSplit.
type splitOptions struct {
	testSize float64
	seed     int64
	hasSeed  bool
}

// SplitOption is a functional option for TrainTestSplit.
type SplitOption func(*splitOptions)

// WithTestSize sets the fraction of data to use for the test set (default 0.2).
func WithTestSize(size float64) SplitOption {
	return func(o *splitOptions) {
		o.testSize = size
	}
}

// WithSeed sets the random seed for reproducible splits.
func WithSeed(seed int64) SplitOption {
	return func(o *splitOptions) {
		o.seed = seed
		o.hasSeed = true
	}
}

// TrainTestSplit splits a DataFrame into training and test sets.
//
// xCols specifies the feature column names; yCol specifies the target column.
// The split is shuffled randomly (use WithSeed for reproducibility).
func TrainTestSplit(df dataframe.DataFrame, xCols []string, yCol string, opts ...SplitOption) (SplitResult, error) {
	cfg := &splitOptions{testSize: 0.2}
	for _, o := range opts {
		o(cfg)
	}
	if cfg.testSize <= 0 || cfg.testSize >= 1 {
		return SplitResult{}, fmt.Errorf("ml: testSize must be in (0, 1), got %f", cfg.testSize)
	}

	nRows := df.Nrow()
	if nRows == 0 {
		return SplitResult{}, fmt.Errorf("ml: DataFrame is empty")
	}

	// Build shuffled index
	idx := make([]int, nRows)
	for i := range idx {
		idx[i] = i
	}
	var rng *rand.Rand
	if cfg.hasSeed {
		rng = rand.New(rand.NewSource(cfg.seed)) //nolint:gosec
	} else {
		rng = rand.New(rand.NewSource(rand.Int63())) //nolint:gosec
	}
	rng.Shuffle(nRows, func(i, j int) { idx[i], idx[j] = idx[j], idx[i] })

	nTest := int(float64(nRows) * cfg.testSize)
	if nTest == 0 {
		nTest = 1
	}
	nTrain := nRows - nTest

	trainIdx := idx[:nTrain]
	testIdx := idx[nTrain:]

	// Extract X feature matrix
	xDF := df.Select(xCols)
	if xDF.Err != nil {
		return SplitResult{}, fmt.Errorf("ml: selecting x columns: %w", xDF.Err)
	}
	xAll, err := DataFrameToMat(xDF)
	if err != nil {
		return SplitResult{}, fmt.Errorf("ml: converting X to matrix: %w", err)
	}

	// Extract Y target series
	yS := df.Col(yCol)
	if yS.Err != nil {
		return SplitResult{}, fmt.Errorf("ml: selecting y column %q: %w", yCol, yS.Err)
	}
	yAll := yS.Float()

	nFeatures := len(xCols)

	xTrainData := make([]float64, nTrain*nFeatures)
	xTestData := make([]float64, nTest*nFeatures)
	yTrain := make([]float64, nTrain)
	yTest := make([]float64, nTest)

	for i, ri := range trainIdx {
		for j := 0; j < nFeatures; j++ {
			xTrainData[i*nFeatures+j] = xAll.At(ri, j)
		}
		yTrain[i] = yAll[ri]
	}
	for i, ri := range testIdx {
		for j := 0; j < nFeatures; j++ {
			xTestData[i*nFeatures+j] = xAll.At(ri, j)
		}
		yTest[i] = yAll[ri]
	}

	return SplitResult{
		XTrain: mat.NewDense(nTrain, nFeatures, xTrainData),
		XTest:  mat.NewDense(nTest, nFeatures, xTestData),
		YTrain: yTrain,
		YTest:  yTest,
	}, nil
}
