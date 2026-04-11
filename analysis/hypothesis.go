package analysis

import (
	"fmt"
	"math"

	"github.com/go-gota/gota/dataframe"
	"gonum.org/v1/gonum/stat"
	"gonum.org/v1/gonum/stat/distuv"
)

// TestResult holds the output of a statistical hypothesis test.
type TestResult struct {
	TestName         string
	Statistic        float64
	PValue           float64
	DegreesOfFreedom float64
	Significant      bool
	Alpha            float64
}

// TTest performs a two-sample t-test between two columns.
func TTest(df *dataframe.DataFrame, col1, col2 string, opts ...AnalysisOption) (*TestResult, error) {
	cfg := applyOpts(opts)
	x := extractFloats(df.Col(col1))
	y := extractFloats(df.Col(col2))
	if len(x) < 2 || len(y) < 2 {
		return nil, fmt.Errorf("need at least 2 values per column for t-test")
	}

	meanX := stat.Mean(x, nil)
	meanY := stat.Mean(y, nil)
	varX := stat.Variance(x, nil)
	varY := stat.Variance(y, nil)
	nX := float64(len(x))
	nY := float64(len(y))

	// Welch's t-test (unequal variances)
	t := (meanX - meanY) / math.Sqrt(varX/nX+varY/nY)

	// Welch-Satterthwaite degrees of freedom
	num := math.Pow(varX/nX+varY/nY, 2)
	den := math.Pow(varX/nX, 2)/(nX-1) + math.Pow(varY/nY, 2)/(nY-1)
	df_val := num / den

	dist := distuv.StudentsT{Mu: 0, Sigma: 1, Nu: df_val}
	pValue := 2 * (1 - dist.CDF(math.Abs(t)))

	return &TestResult{
		TestName:         "Welch's t-test",
		Statistic:        t,
		PValue:           pValue,
		DegreesOfFreedom: df_val,
		Significant:      pValue < cfg.alpha,
		Alpha:            cfg.alpha,
	}, nil
}

// OneSampleTTest tests whether the mean of a column equals mu.
func OneSampleTTest(df *dataframe.DataFrame, col string, mu float64, opts ...AnalysisOption) (*TestResult, error) {
	cfg := applyOpts(opts)
	x := extractFloats(df.Col(col))
	if len(x) < 2 {
		return nil, fmt.Errorf("need at least 2 values for one-sample t-test")
	}

	mean := stat.Mean(x, nil)
	stddev := math.Sqrt(stat.Variance(x, nil))
	n := float64(len(x))
	t := (mean - mu) / (stddev / math.Sqrt(n))
	dfVal := n - 1

	dist := distuv.StudentsT{Mu: 0, Sigma: 1, Nu: dfVal}
	pValue := 2 * (1 - dist.CDF(math.Abs(t)))

	return &TestResult{
		TestName:         "One-sample t-test",
		Statistic:        t,
		PValue:           pValue,
		DegreesOfFreedom: dfVal,
		Significant:      pValue < cfg.alpha,
		Alpha:            cfg.alpha,
	}, nil
}

// ANOVA performs one-way ANOVA across groups.
func ANOVA(df *dataframe.DataFrame, valueCol, groupCol string, opts ...AnalysisOption) (*TestResult, error) {
	cfg := applyOpts(opts)

	groups := make(map[string][]float64)
	valSeries := df.Col(valueCol)
	grpSeries := df.Col(groupCol)

	for i := 0; i < df.Nrow(); i++ {
		grp := fmt.Sprintf("%v", grpSeries.Val(i))
		if f, ok := toFloat(valSeries.Val(i)); ok && !math.IsNaN(f) {
			groups[grp] = append(groups[grp], f)
		}
	}

	if len(groups) < 2 {
		return nil, fmt.Errorf("ANOVA requires at least 2 groups, got %d", len(groups))
	}

	// Calculate overall mean
	var allVals []float64
	for _, vals := range groups {
		allVals = append(allVals, vals...)
	}
	grandMean := stat.Mean(allVals, nil)

	// Between-group sum of squares
	ssb := 0.0
	for _, vals := range groups {
		groupMean := stat.Mean(vals, nil)
		ssb += float64(len(vals)) * math.Pow(groupMean-grandMean, 2)
	}

	// Within-group sum of squares
	ssw := 0.0
	for _, vals := range groups {
		groupMean := stat.Mean(vals, nil)
		for _, v := range vals {
			ssw += math.Pow(v-groupMean, 2)
		}
	}

	k := float64(len(groups))
	n := float64(len(allVals))
	dfBetween := k - 1
	dfWithin := n - k

	if dfWithin <= 0 {
		return nil, fmt.Errorf("not enough data points for ANOVA")
	}

	msb := ssb / dfBetween
	msw := ssw / dfWithin
	fStat := msb / msw

	// F-distribution p-value
	fDist := distuv.F{D1: dfBetween, D2: dfWithin}
	pValue := 1 - fDist.CDF(fStat)

	return &TestResult{
		TestName:         "One-way ANOVA",
		Statistic:        fStat,
		PValue:           pValue,
		DegreesOfFreedom: dfBetween,
		Significant:      pValue < cfg.alpha,
		Alpha:            cfg.alpha,
	}, nil
}
