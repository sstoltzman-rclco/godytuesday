package ml

import (
	"math"
	"sort"
	"testing"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
	"gonum.org/v1/gonum/mat"
)

// ---- helpers ----------------------------------------------------------------

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// makeLinearDF builds a DataFrame with columns "x" and "y" where y = slope*x + intercept.
func makeLinearDF(n int, slope, intercept float64) dataframe.DataFrame {
	xs := make([]float64, n)
	ys := make([]float64, n)
	for i := 0; i < n; i++ {
		xs[i] = float64(i)
		ys[i] = slope*xs[i] + intercept
	}
	return dataframe.New(
		series.New(xs, series.Float, "x"),
		series.New(ys, series.Float, "y"),
	)
}

// ---- TrainTestSplit ---------------------------------------------------------

func TestTrainTestSplit_Ratio(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		testSize float64
	}{
		{"20pct_100rows", 100, 0.2},
		{"30pct_50rows", 50, 0.3},
		{"10pct_200rows", 200, 0.1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			df := makeLinearDF(tc.n, 1.0, 0.0)
			result, err := TrainTestSplit(df, []string{"x"}, "y",
				WithTestSize(tc.testSize), WithSeed(42))
			if err != nil {
				t.Fatalf("TrainTestSplit error: %v", err)
			}

			nTest, _ := result.XTest.Dims()
			nTrain, _ := result.XTrain.Dims()

			if nTest+nTrain != tc.n {
				t.Errorf("train+test = %d, want %d", nTest+nTrain, tc.n)
			}

			gotRatio := float64(nTest) / float64(tc.n)
			if abs(gotRatio-tc.testSize) > 0.05 {
				t.Errorf("test ratio %.3f, want ~%.3f", gotRatio, tc.testSize)
			}
		})
	}
}

func TestTrainTestSplit_CoversAllData(t *testing.T) {
	n := 20
	df := makeLinearDF(n, 2.0, 1.0)
	result, err := TrainTestSplit(df, []string{"x"}, "y",
		WithTestSize(0.25), WithSeed(7))
	if err != nil {
		t.Fatalf("TrainTestSplit error: %v", err)
	}

	// Collect all Y values from both sets and verify the multiset matches original.
	allYs := append(result.YTrain, result.YTest...)
	sort.Float64s(allYs)

	originalYs := df.Col("y").Float()
	sort.Float64s(originalYs)

	if len(allYs) != len(originalYs) {
		t.Fatalf("length mismatch: got %d, want %d", len(allYs), len(originalYs))
	}
	for i := range allYs {
		if abs(allYs[i]-originalYs[i]) > 1e-9 {
			t.Errorf("value mismatch at index %d: got %v, want %v", i, allYs[i], originalYs[i])
		}
	}
}

func TestTrainTestSplit_Reproducible(t *testing.T) {
	df := makeLinearDF(50, 1.0, 0.0)
	r1, err1 := TrainTestSplit(df, []string{"x"}, "y", WithTestSize(0.2), WithSeed(99))
	r2, err2 := TrainTestSplit(df, []string{"x"}, "y", WithTestSize(0.2), WithSeed(99))
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected errors: %v, %v", err1, err2)
	}
	for i := range r1.YTest {
		if r1.YTest[i] != r2.YTest[i] {
			t.Errorf("seeded split not reproducible at index %d", i)
		}
	}
}

func TestTrainTestSplit_Errors(t *testing.T) {
	df := makeLinearDF(10, 1.0, 0.0)

	if _, err := TrainTestSplit(df, []string{"x"}, "y", WithTestSize(0.0)); err == nil {
		t.Error("expected error for testSize=0")
	}
	if _, err := TrainTestSplit(df, []string{"x"}, "y", WithTestSize(1.0)); err == nil {
		t.Error("expected error for testSize=1")
	}

	emptyDF := dataframe.New(series.New([]float64{}, series.Float, "x"))
	if _, err := TrainTestSplit(emptyDF, []string{"x"}, "y"); err == nil {
		t.Error("expected error for empty DataFrame")
	}
}

// ---- LinearRegression -------------------------------------------------------

func TestLinearRegression_FitPredict(t *testing.T) {
	// y = 2x + 1, perfect linear data → R² should be 1 and coefficients exact.
	n := 20
	xData := make([]float64, n)
	yData := make([]float64, n)
	for i := 0; i < n; i++ {
		xData[i] = float64(i)
		yData[i] = 2.0*xData[i] + 1.0
	}
	X := mat.NewDense(n, 1, xData)
	yMat := mat.NewDense(n, 1, yData)

	lr := NewLinearRegression()
	if err := lr.Fit(X, yMat); err != nil {
		t.Fatalf("Fit error: %v", err)
	}

	res, err := Coefficients(lr)
	if err != nil {
		t.Fatalf("Coefficients error: %v", err)
	}

	if abs(res.Intercept-1.0) > 1e-6 {
		t.Errorf("intercept = %.6f, want 1.0", res.Intercept)
	}
	if len(res.Coefficients) != 1 || abs(res.Coefficients[0]-2.0) > 1e-6 {
		t.Errorf("coefficient = %v, want [2.0]", res.Coefficients)
	}
	if abs(res.RSquared-1.0) > 1e-6 {
		t.Errorf("R² = %.6f, want 1.0", res.RSquared)
	}
}

func TestLinearRegression_Predict(t *testing.T) {
	n := 10
	xData := make([]float64, n)
	yData := make([]float64, n)
	for i := 0; i < n; i++ {
		xData[i] = float64(i)
		yData[i] = 2.0*xData[i] + 1.0
	}
	X := mat.NewDense(n, 1, xData)
	yMat := mat.NewDense(n, 1, yData)

	lr := NewLinearRegression()
	if err := lr.Fit(X, yMat); err != nil {
		t.Fatalf("Fit error: %v", err)
	}

	// Predict on new points
	xNew := mat.NewDense(3, 1, []float64{10.0, 20.0, 30.0})
	preds, err := lr.Predict(xNew)
	if err != nil {
		t.Fatalf("Predict error: %v", err)
	}

	expected := []float64{21.0, 41.0, 61.0}
	for i, p := range preds {
		if abs(p-expected[i]) > 1e-6 {
			t.Errorf("pred[%d] = %.6f, want %.6f", i, p, expected[i])
		}
	}
}

func TestLinearRegression_HighRSquared(t *testing.T) {
	// Near-perfect data with tiny noise → R² > 0.99.
	n := 50
	xData := make([]float64, n)
	yData := make([]float64, n)
	for i := 0; i < n; i++ {
		xData[i] = float64(i)
		yData[i] = 3.0*xData[i] + 5.0 + 0.01*math.Sin(float64(i))
	}
	X := mat.NewDense(n, 1, xData)
	yMat := mat.NewDense(n, 1, yData)

	lr := NewLinearRegression()
	if err := lr.Fit(X, yMat); err != nil {
		t.Fatalf("Fit error: %v", err)
	}
	res, err := Coefficients(lr)
	if err != nil {
		t.Fatalf("Coefficients error: %v", err)
	}
	if res.RSquared < 0.99 {
		t.Errorf("R² = %.4f, want > 0.99", res.RSquared)
	}
}

func TestLinearRegression_PredictBeforeFit(t *testing.T) {
	lr := NewLinearRegression()
	xNew := mat.NewDense(1, 1, []float64{1.0})
	if _, err := lr.Predict(xNew); err == nil {
		t.Error("expected error when Predict called before Fit")
	}
}

func TestLinearRegression_Name(t *testing.T) {
	lr := NewLinearRegression()
	if lr.Name() != "LinearRegression" {
		t.Errorf("Name() = %q, want %q", lr.Name(), "LinearRegression")
	}
}

// ---- KNN --------------------------------------------------------------------

// twoClassData creates two clearly-separated clusters: class 0 near 0, class 1 near 10.
func twoClassData() (X *mat.Dense, y *mat.Dense) {
	xData := []float64{
		0.1, 0.2, 0.3, 0.4, 0.5,
		9.6, 9.7, 9.8, 9.9, 10.0,
	}
	yData := []float64{
		0, 0, 0, 0, 0,
		1, 1, 1, 1, 1,
	}
	return mat.NewDense(10, 1, xData), mat.NewDense(10, 1, yData)
}

func TestKNN_PerfectSeparation(t *testing.T) {
	tests := []struct {
		k int
	}{
		{1}, {3}, {5},
	}
	for _, tc := range tests {
		t.Run("", func(t *testing.T) {
			X, y := twoClassData()
			knn := NewKNN(tc.k)
			if err := knn.Fit(X, y); err != nil {
				t.Fatalf("Fit error: %v", err)
			}

			// Test on same data — should be perfect.
			preds, err := knn.Predict(X)
			if err != nil {
				t.Fatalf("Predict error: %v", err)
			}
			ySlice := MatToSlice(y)
			correct := 0
			for i, p := range preds {
				if p == ySlice[i] {
					correct++
				}
			}
			acc := float64(correct) / float64(len(preds))
			if acc < 1.0 {
				t.Errorf("k=%d accuracy = %.2f, want 1.0", tc.k, acc)
			}
		})
	}
}

func TestKNN_Classes(t *testing.T) {
	X, y := twoClassData()
	knn := NewKNN(1)
	if err := knn.Fit(X, y); err != nil {
		t.Fatalf("Fit error: %v", err)
	}
	classes := knn.Classes()
	if len(classes) != 2 {
		t.Fatalf("Classes() len = %d, want 2", len(classes))
	}
	if classes[0] != 0 || classes[1] != 1 {
		t.Errorf("Classes() = %v, want [0 1]", classes)
	}
}

func TestKNN_PredictProba(t *testing.T) {
	X, y := twoClassData()
	knn := NewKNN(5)
	if err := knn.Fit(X, y); err != nil {
		t.Fatalf("Fit error: %v", err)
	}

	// Predict on a clearly class-0 point.
	xNew := mat.NewDense(1, 1, []float64{0.15})
	probas, err := knn.PredictProba(xNew)
	if err != nil {
		t.Fatalf("PredictProba error: %v", err)
	}
	if len(probas) != 1 || len(probas[0]) != 2 {
		t.Fatalf("unexpected proba shape")
	}
	// Class 0 probability should dominate
	if probas[0][0] <= probas[0][1] {
		t.Errorf("expected class-0 proba > class-1 proba, got %v", probas[0])
	}
}

func TestKNN_Errors(t *testing.T) {
	knn := NewKNN(1)
	xNew := mat.NewDense(1, 1, []float64{0.5})
	if _, err := knn.Predict(xNew); err == nil {
		t.Error("expected error when Predict called before Fit")
	}

	// k > nSamples
	X := mat.NewDense(2, 1, []float64{0, 1})
	y := mat.NewDense(2, 1, []float64{0, 1})
	k100 := NewKNN(100)
	if err := k100.Fit(X, y); err == nil {
		t.Error("expected error when k > nSamples")
	}
}

// ---- KMeans -----------------------------------------------------------------

// twoClusterData returns 20 points: 10 near (0,0), 10 near (100,100).
func twoClusterData() *mat.Dense {
	data := make([]float64, 40)
	for i := 0; i < 10; i++ {
		data[i*2] = float64(i) * 0.1
		data[i*2+1] = float64(i) * 0.1
	}
	for i := 0; i < 10; i++ {
		data[(10+i)*2] = 100.0 + float64(i)*0.1
		data[(10+i)*2+1] = 100.0 + float64(i)*0.1
	}
	return mat.NewDense(20, 2, data)
}

func TestKMeans_TwoClearClusters(t *testing.T) {
	X := twoClusterData()
	km := NewKMeans(2, WithKMeansSeed(42))
	result, err := km.Fit(X)
	if err != nil {
		t.Fatalf("KMeans.Fit error: %v", err)
	}

	if len(result.Labels) != 20 {
		t.Fatalf("Labels length = %d, want 20", len(result.Labels))
	}

	// All points in the first group should share one label, second group the other.
	label0 := result.Labels[0]
	for i := 1; i < 10; i++ {
		if result.Labels[i] != label0 {
			t.Errorf("point %d has label %d, want %d (same as point 0)", i, result.Labels[i], label0)
		}
	}
	label1 := result.Labels[10]
	for i := 11; i < 20; i++ {
		if result.Labels[i] != label1 {
			t.Errorf("point %d has label %d, want %d (same as point 10)", i, result.Labels[i], label1)
		}
	}
	if label0 == label1 {
		t.Error("both clusters got the same label")
	}
}

func TestKMeans_CentersShape(t *testing.T) {
	X := twoClusterData()
	km := NewKMeans(2, WithKMeansSeed(1))
	result, err := km.Fit(X)
	if err != nil {
		t.Fatalf("KMeans.Fit error: %v", err)
	}
	r, c := result.Centers.Dims()
	if r != 2 || c != 2 {
		t.Errorf("Centers shape = (%d,%d), want (2,2)", r, c)
	}
}

func TestKMeans_InertiaPositive(t *testing.T) {
	X := twoClusterData()
	km := NewKMeans(2, WithKMeansSeed(1))
	result, err := km.Fit(X)
	if err != nil {
		t.Fatalf("KMeans.Fit error: %v", err)
	}
	if result.Inertia < 0 {
		t.Errorf("Inertia = %.4f, want >= 0", result.Inertia)
	}
}

func TestKMeans_LabelsCount(t *testing.T) {
	X := twoClusterData()
	km := NewKMeans(3, WithKMeansSeed(5))
	result, err := km.Fit(X)
	if err != nil {
		t.Fatalf("KMeans.Fit error: %v", err)
	}
	seen := map[int]bool{}
	for _, l := range result.Labels {
		seen[l] = true
	}
	// Should have at most k distinct labels
	if len(seen) > 3 {
		t.Errorf("got %d distinct labels, want <= 3", len(seen))
	}
}

func TestKMeans_Error_KGreaterThanSamples(t *testing.T) {
	X := mat.NewDense(2, 1, []float64{1, 2})
	km := NewKMeans(5, WithKMeansSeed(1))
	if _, err := km.Fit(X); err == nil {
		t.Error("expected error when k > nSamples")
	}
}

// ---- PCA --------------------------------------------------------------------

// correlated4D creates 30 samples with 4 features, where the first two are
// linearly related (high variance) and the last two are near-constant.
// After PCA the first component should explain most variance.
func correlated4D() *mat.Dense {
	n := 30
	data := make([]float64, n*4)
	for i := 0; i < n; i++ {
		v := float64(i) * 2.0
		data[i*4+0] = v
		data[i*4+1] = v + 0.01*float64(i%3)
		data[i*4+2] = 0.001 * float64(i%2)
		data[i*4+3] = 0.001 * float64(i%3)
	}
	return mat.NewDense(n, 4, data)
}

func TestPCA_OutputShape(t *testing.T) {
	X := correlated4D()
	pca := NewPCA(2)
	res, err := pca.FitTransform(X)
	if err != nil {
		t.Fatalf("PCA.FitTransform error: %v", err)
	}

	r, c := res.Transformed.Dims()
	if r != 30 || c != 2 {
		t.Errorf("Transformed shape = (%d,%d), want (30,2)", r, c)
	}

	cr, cc := res.Components.Dims()
	if cr != 2 || cc != 4 {
		t.Errorf("Components shape = (%d,%d), want (2,4)", cr, cc)
	}
}

func TestPCA_ExplainedVarianceRatioSums(t *testing.T) {
	X := correlated4D()
	pca := NewPCA(4)
	res, err := pca.FitTransform(X)
	if err != nil {
		t.Fatalf("PCA.FitTransform error: %v", err)
	}

	total := 0.0
	for _, v := range res.ExplainedVarianceRatio {
		if v < 0 {
			t.Errorf("negative EVR value: %v", v)
		}
		total += v
	}
	if abs(total-1.0) > 1e-6 {
		t.Errorf("ExplainedVarianceRatio sum = %.6f, want 1.0", total)
	}
}

func TestPCA_FirstComponentExplainsMore(t *testing.T) {
	// With highly correlated data the first PC should dominate.
	X := correlated4D()
	pca := NewPCA(2)
	res, err := pca.FitTransform(X)
	if err != nil {
		t.Fatalf("PCA.FitTransform error: %v", err)
	}
	if res.ExplainedVarianceRatio[0] < 0.9 {
		t.Errorf("first PC EVR = %.4f, want > 0.9", res.ExplainedVarianceRatio[0])
	}
}

func TestPCA_Transform(t *testing.T) {
	X := correlated4D()
	pca := NewPCA(2)
	if _, err := pca.FitTransform(X); err != nil {
		t.Fatalf("FitTransform error: %v", err)
	}

	xNew := mat.NewDense(3, 4, []float64{
		0, 0, 0, 0,
		2, 2, 0, 0,
		4, 4, 0, 0,
	})
	out, err := pca.Transform(xNew)
	if err != nil {
		t.Fatalf("Transform error: %v", err)
	}
	r, c := out.Dims()
	if r != 3 || c != 2 {
		t.Errorf("Transform output shape = (%d,%d), want (3,2)", r, c)
	}
}

func TestPCA_TransformBeforeFit(t *testing.T) {
	pca := NewPCA(2)
	xNew := mat.NewDense(1, 4, []float64{1, 2, 3, 4})
	if _, err := pca.Transform(xNew); err == nil {
		t.Error("expected error when Transform called before FitTransform")
	}
}

func TestPCA_ErrorNComponentsGtFeatures(t *testing.T) {
	X := mat.NewDense(5, 2, []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
	pca := NewPCA(5)
	if _, err := pca.FitTransform(X); err == nil {
		t.Error("expected error when nComponents > nFeatures")
	}
}

// ---- Evaluate ---------------------------------------------------------------

func TestEvaluate_PerfectPredictions(t *testing.T) {
	yTrue := []float64{0, 0, 1, 1, 0, 1}
	yPred := []float64{0, 0, 1, 1, 0, 1}
	m, err := Evaluate(yTrue, yPred)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if abs(m.Accuracy-1.0) > 1e-9 {
		t.Errorf("Accuracy = %.4f, want 1.0", m.Accuracy)
	}
	if abs(m.Precision-1.0) > 1e-9 {
		t.Errorf("Precision = %.4f, want 1.0", m.Precision)
	}
	if abs(m.Recall-1.0) > 1e-9 {
		t.Errorf("Recall = %.4f, want 1.0", m.Recall)
	}
	if abs(m.F1-1.0) > 1e-9 {
		t.Errorf("F1 = %.4f, want 1.0", m.F1)
	}
}

func TestEvaluate_AllWrong(t *testing.T) {
	yTrue := []float64{0, 0, 0, 1, 1, 1}
	yPred := []float64{1, 1, 1, 0, 0, 0}
	m, err := Evaluate(yTrue, yPred)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if abs(m.Accuracy) > 1e-9 {
		t.Errorf("Accuracy = %.4f, want 0.0", m.Accuracy)
	}
}

func TestEvaluate_KnownValues(t *testing.T) {
	// 4 correct out of 5 → accuracy 0.8
	yTrue := []float64{0, 0, 1, 1, 1}
	yPred := []float64{0, 1, 1, 1, 1}
	m, err := Evaluate(yTrue, yPred)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if abs(m.Accuracy-0.8) > 1e-9 {
		t.Errorf("Accuracy = %.4f, want 0.8", m.Accuracy)
	}
}

func TestEvaluate_MultiClass(t *testing.T) {
	yTrue := []float64{0, 1, 2, 0, 1, 2}
	yPred := []float64{0, 1, 2, 0, 1, 2}
	m, err := Evaluate(yTrue, yPred)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if abs(m.Accuracy-1.0) > 1e-9 {
		t.Errorf("Accuracy = %.4f, want 1.0", m.Accuracy)
	}
}

func TestEvaluate_Errors(t *testing.T) {
	if _, err := Evaluate([]float64{0, 1}, []float64{0}); err == nil {
		t.Error("expected error for length mismatch")
	}
	if _, err := Evaluate(nil, nil); err == nil {
		t.Error("expected error for empty input")
	}
}

func TestConfusionMatrixFrom_Basic(t *testing.T) {
	yTrue := []float64{0, 0, 1, 1}
	yPred := []float64{0, 1, 0, 1}
	cm, err := ConfusionMatrixFrom(yTrue, yPred)
	if err != nil {
		t.Fatalf("ConfusionMatrixFrom error: %v", err)
	}
	// Expect 2x2: [[1,1],[1,1]]
	if len(cm.Classes) != 2 {
		t.Fatalf("Classes = %v, want 2 classes", cm.Classes)
	}
	// TP for class 0 and class 1 are both 1
	if cm.Matrix[0][0] != 1 || cm.Matrix[1][1] != 1 {
		t.Errorf("unexpected diagonal: %v", cm.Matrix)
	}
}

// ---- StandardScaler ---------------------------------------------------------

func TestStandardScaler_ZeroMeanUnitVariance(t *testing.T) {
	vals := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	df := dataframe.New(series.New(vals, series.Float, "v"))

	scaler := NewStandardScaler()
	out, err := scaler.FitTransform(df)
	if err != nil {
		t.Fatalf("FitTransform error: %v", err)
	}

	scaled := out.Col("v").Float()

	// Mean should be ~0
	mean := 0.0
	for _, v := range scaled {
		mean += v
	}
	mean /= float64(len(scaled))
	if abs(mean) > 1e-9 {
		t.Errorf("mean after scaling = %.10f, want ~0", mean)
	}

	// Std should be ~1
	variance := 0.0
	for _, v := range scaled {
		d := v - mean
		variance += d * d
	}
	std := math.Sqrt(variance / float64(len(scaled)))
	if abs(std-1.0) > 1e-6 {
		t.Errorf("std after scaling = %.6f, want ~1.0", std)
	}
}

func TestStandardScaler_TransformBeforeFit(t *testing.T) {
	df := dataframe.New(series.New([]float64{1, 2, 3}, series.Float, "v"))
	scaler := NewStandardScaler()
	if _, err := scaler.Transform(df); err == nil {
		t.Error("expected error when Transform called before Fit")
	}
}

func TestStandardScaler_ConstantColumn(t *testing.T) {
	// Constant column: scaler should return 0 for all values (std ≈ 0).
	df := dataframe.New(series.New([]float64{5, 5, 5, 5}, series.Float, "v"))
	scaler := NewStandardScaler()
	out, err := scaler.FitTransform(df)
	if err != nil {
		t.Fatalf("FitTransform error: %v", err)
	}
	for _, v := range out.Col("v").Float() {
		if abs(v) > 1e-9 {
			t.Errorf("expected 0 for constant column, got %.10f", v)
		}
	}
}

func TestStandardScaler_Name(t *testing.T) {
	s := NewStandardScaler()
	if s.Name() != "StandardScaler" {
		t.Errorf("Name() = %q, want StandardScaler", s.Name())
	}
}

// ---- MinMaxScaler -----------------------------------------------------------

func TestMinMaxScaler_RangeZeroToOne(t *testing.T) {
	tests := []struct {
		name string
		vals []float64
	}{
		{"integers", []float64{0, 1, 2, 3, 4, 5}},
		{"negatives", []float64{-5, -3, -1, 0, 2, 4}},
		{"floats", []float64{1.5, 2.5, 3.5, 7.0, 10.0}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			df := dataframe.New(series.New(tc.vals, series.Float, "v"))
			scaler := NewMinMaxScaler()
			out, err := scaler.FitTransform(df)
			if err != nil {
				t.Fatalf("FitTransform error: %v", err)
			}
			for _, v := range out.Col("v").Float() {
				if v < -1e-9 || v > 1.0+1e-9 {
					t.Errorf("value %.6f outside [0, 1]", v)
				}
			}
			// Min should map to 0, max to 1
			scaled := out.Col("v").Float()
			minV, maxV := scaled[0], scaled[0]
			for _, s := range scaled {
				if s < minV {
					minV = s
				}
				if s > maxV {
					maxV = s
				}
			}
			if abs(minV) > 1e-9 {
				t.Errorf("min after scaling = %.10f, want 0", minV)
			}
			if abs(maxV-1.0) > 1e-9 {
				t.Errorf("max after scaling = %.10f, want 1", maxV)
			}
		})
	}
}

func TestMinMaxScaler_TransformBeforeFit(t *testing.T) {
	df := dataframe.New(series.New([]float64{1, 2, 3}, series.Float, "v"))
	scaler := NewMinMaxScaler()
	if _, err := scaler.Transform(df); err == nil {
		t.Error("expected error when Transform called before Fit")
	}
}

func TestMinMaxScaler_ConstantColumn(t *testing.T) {
	df := dataframe.New(series.New([]float64{7, 7, 7}, series.Float, "v"))
	scaler := NewMinMaxScaler()
	out, err := scaler.FitTransform(df)
	if err != nil {
		t.Fatalf("FitTransform error: %v", err)
	}
	for _, v := range out.Col("v").Float() {
		if abs(v) > 1e-9 {
			t.Errorf("expected 0 for constant column, got %.10f", v)
		}
	}
}

func TestMinMaxScaler_FitThenTransformNewData(t *testing.T) {
	trainDF := dataframe.New(series.New([]float64{0, 5, 10}, series.Float, "v"))
	scaler := NewMinMaxScaler()
	if err := scaler.Fit(trainDF); err != nil {
		t.Fatalf("Fit error: %v", err)
	}

	// New data within the fitted range
	testDF := dataframe.New(series.New([]float64{0, 5, 10}, series.Float, "v"))
	out, err := scaler.Transform(testDF)
	if err != nil {
		t.Fatalf("Transform error: %v", err)
	}
	expected := []float64{0.0, 0.5, 1.0}
	got := out.Col("v").Float()
	for i, v := range got {
		if abs(v-expected[i]) > 1e-9 {
			t.Errorf("scaled[%d] = %.10f, want %.10f", i, v, expected[i])
		}
	}
}

func TestMinMaxScaler_Name(t *testing.T) {
	s := NewMinMaxScaler()
	if s.Name() != "MinMaxScaler" {
		t.Errorf("Name() = %q, want MinMaxScaler", s.Name())
	}
}

// ---- DataFrameToMat / VecToMat / MatToSlice (utility) ----------------------

func TestDataFrameToMat_Basic(t *testing.T) {
	df := dataframe.New(
		series.New([]float64{1, 2, 3}, series.Float, "a"),
		series.New([]float64{4, 5, 6}, series.Float, "b"),
	)
	m, err := DataFrameToMat(df)
	if err != nil {
		t.Fatalf("DataFrameToMat error: %v", err)
	}
	r, c := m.Dims()
	if r != 3 || c != 2 {
		t.Errorf("Dims = (%d,%d), want (3,2)", r, c)
	}
}

func TestVecToMat_Basic(t *testing.T) {
	s := series.New([]float64{10, 20, 30}, series.Float, "v")
	m, err := VecToMat(s)
	if err != nil {
		t.Fatalf("VecToMat error: %v", err)
	}
	r, c := m.Dims()
	if r != 3 || c != 1 {
		t.Errorf("Dims = (%d,%d), want (3,1)", r, c)
	}
	for i, want := range []float64{10, 20, 30} {
		if abs(m.At(i, 0)-want) > 1e-9 {
			t.Errorf("m.At(%d,0) = %.4f, want %.4f", i, m.At(i, 0), want)
		}
	}
}

func TestMatToSlice_Basic(t *testing.T) {
	m := mat.NewDense(3, 1, []float64{7, 8, 9})
	s := MatToSlice(m)
	expected := []float64{7, 8, 9}
	if len(s) != len(expected) {
		t.Fatalf("len = %d, want %d", len(s), len(expected))
	}
	for i, v := range s {
		if abs(v-expected[i]) > 1e-9 {
			t.Errorf("s[%d] = %.4f, want %.4f", i, v, expected[i])
		}
	}
}
