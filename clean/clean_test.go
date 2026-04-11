package clean

import (
	"math"
	"testing"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

func testDF() *dataframe.DataFrame {
	df := dataframe.New(
		series.New([]float64{1, 2, math.NaN(), 4, 5}, series.Float, "x"),
		series.New([]float64{10, 20, 30, 40, 50}, series.Float, "y"),
		series.New([]string{"a", "b", "c", "d", "e"}, series.String, "label"),
	)
	return &df
}

func TestMissingReport(t *testing.T) {
	df := testDF()
	report := MissingReport(df)
	if report.Nrow() != 3 {
		t.Errorf("rows = %d, want 3 (one per column)", report.Nrow())
	}
}

func TestDropNA(t *testing.T) {
	df := testDF()
	result := DropNA(df)
	if result.Nrow() != 4 {
		t.Errorf("rows = %d, want 4 (dropped 1 NaN row)", result.Nrow())
	}
}

func TestFillNAMean(t *testing.T) {
	df := testDF()
	result, err := FillNA(df, FillMean, WithColumns("x"))
	if err != nil {
		t.Fatalf("FillNA(Mean) error = %v", err)
	}
	if result.Nrow() != 5 {
		t.Errorf("rows = %d, want 5", result.Nrow())
	}
	// Mean of 1,2,4,5 = 3.0
	val := result.Col("x").Val(2)
	f, ok := val.(float64)
	if !ok || math.Abs(f-3.0) > 0.01 {
		t.Errorf("filled value = %v, want 3.0", val)
	}
}

func TestFillNAMedian(t *testing.T) {
	df := testDF()
	result, err := FillNA(df, FillMedian, WithColumns("x"))
	if err != nil {
		t.Fatalf("FillNA(Median) error = %v", err)
	}
	val := result.Col("x").Val(2)
	f, ok := val.(float64)
	// Median of 1,2,4,5 = 3.0
	if !ok || math.Abs(f-3.0) > 0.01 {
		t.Errorf("filled value = %v, want 3.0", val)
	}
}

func TestDeduplicate(t *testing.T) {
	df := dataframe.New(
		series.New([]int{1, 2, 1, 3, 2}, series.Int, "x"),
		series.New([]string{"a", "b", "a", "c", "b"}, series.String, "y"),
	)
	result := Deduplicate(&df)
	if result.Nrow() != 3 {
		t.Errorf("rows = %d, want 3 (removed 2 duplicates)", result.Nrow())
	}
}

func TestNormalize(t *testing.T) {
	df := dataframe.New(
		series.New([]float64{1, 2, 3, 4, 5}, series.Float, "x"),
	)
	result, scaler, err := Normalize(&df, NormMinMax)
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}

	// Min-max should give 0,0.25,0.5,0.75,1
	minVal := result.Col("x").Val(0).(float64)
	maxVal := result.Col("x").Val(4).(float64)
	if math.Abs(minVal) > 0.01 {
		t.Errorf("min = %f, want 0", minVal)
	}
	if math.Abs(maxVal-1.0) > 0.01 {
		t.Errorf("max = %f, want 1", maxVal)
	}

	// Test InverseTransform
	inv, err := scaler.InverseTransform(result)
	if err != nil {
		t.Fatalf("InverseTransform() error = %v", err)
	}
	origVal := inv.Col("x").Val(0).(float64)
	if math.Abs(origVal-1.0) > 0.01 {
		t.Errorf("inverse of min = %f, want 1", origVal)
	}
}

func TestRemoveOutliers(t *testing.T) {
	df := dataframe.New(
		series.New([]float64{1, 2, 3, 4, 5, 100}, series.Float, "x"),
	)
	result, err := RemoveOutliers(&df, "x", OutlierIQR)
	if err != nil {
		t.Fatalf("RemoveOutliers() error = %v", err)
	}
	if result.Nrow() != 5 {
		t.Errorf("rows = %d, want 5 (removed outlier 100)", result.Nrow())
	}
}

func TestClipOutliers(t *testing.T) {
	df := dataframe.New(
		series.New([]float64{1, 2, 3, 4, 5, 100}, series.Float, "x"),
	)
	result, err := ClipOutliers(&df, "x", OutlierIQR)
	if err != nil {
		t.Fatalf("ClipOutliers() error = %v", err)
	}
	// Should still have 6 rows but last value clipped
	if result.Nrow() != 6 {
		t.Errorf("rows = %d, want 6", result.Nrow())
	}
	lastVal := result.Col("x").Val(5).(float64)
	if lastVal >= 100 {
		t.Errorf("clipped value = %f, should be < 100", lastVal)
	}
}
