package analysis

import (
	"math"
	"testing"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

func testDF() *dataframe.DataFrame {
	df := dataframe.New(
		series.New([]float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, series.Float, "x"),
		series.New([]float64{2, 4, 5, 4, 5, 7, 8, 9, 10, 12}, series.Float, "y"),
		series.New([]string{"a", "b", "a", "b", "a", "b", "a", "b", "a", "b"}, series.String, "group"),
	)
	return &df
}

func TestSummary(t *testing.T) {
	df := testDF()
	stats, err := Summary(df)
	if err != nil {
		t.Fatalf("Summary() error = %v", err)
	}
	if len(stats) != 2 { // x and y are numeric
		t.Fatalf("got %d stats, want 2", len(stats))
	}

	xStats := stats[0]
	if xStats.Column != "x" {
		t.Errorf("Column = %q, want %q", xStats.Column, "x")
	}
	if xStats.Count != 10 {
		t.Errorf("Count = %d, want 10", xStats.Count)
	}
	if math.Abs(xStats.Mean-5.5) > 0.01 {
		t.Errorf("Mean = %f, want 5.5", xStats.Mean)
	}
	if xStats.Min != 1 {
		t.Errorf("Min = %f, want 1", xStats.Min)
	}
	if xStats.Max != 10 {
		t.Errorf("Max = %f, want 10", xStats.Max)
	}
}

func TestSummaryColumn(t *testing.T) {
	df := testDF()
	s, err := SummaryColumn(df, "x")
	if err != nil {
		t.Fatalf("SummaryColumn() error = %v", err)
	}
	if s.Missing != 0 {
		t.Errorf("Missing = %d, want 0", s.Missing)
	}
	if math.Abs(s.Median-5.5) > 0.01 {
		t.Errorf("Median = %f, want 5.5", s.Median)
	}
}

func TestDescribe(t *testing.T) {
	df := testDF()
	result, err := Describe(df)
	if err != nil {
		t.Fatalf("Describe() error = %v", err)
	}
	if result.Nrow() != 2 {
		t.Errorf("rows = %d, want 2", result.Nrow())
	}
	if result.Ncol() != 9 {
		t.Errorf("cols = %d, want 9", result.Ncol())
	}
}

func TestValueCounts(t *testing.T) {
	df := testDF()
	result, err := ValueCounts(df, "group")
	if err != nil {
		t.Fatalf("ValueCounts() error = %v", err)
	}
	if result.Nrow() != 2 {
		t.Errorf("rows = %d, want 2 (a and b)", result.Nrow())
	}
}

func TestCorrelation(t *testing.T) {
	df := testDF()
	corr, err := Correlation(df, Pearson)
	if err != nil {
		t.Fatalf("Correlation() error = %v", err)
	}
	if len(corr.Columns) != 2 {
		t.Fatalf("got %d columns, want 2", len(corr.Columns))
	}
	// x and y are positively correlated
	r, _ := corr.Get("x", "y")
	if r < 0.9 {
		t.Errorf("Pearson(x,y) = %f, expected > 0.9", r)
	}
	// Diagonal should be 1
	diag, _ := corr.Get("x", "x")
	if math.Abs(diag-1.0) > 0.001 {
		t.Errorf("Pearson(x,x) = %f, want 1.0", diag)
	}
}

func TestTTest(t *testing.T) {
	df := testDF()
	result, err := TTest(df, "x", "y", WithAlpha(0.05))
	if err != nil {
		t.Fatalf("TTest() error = %v", err)
	}
	if result.TestName != "Welch's t-test" {
		t.Errorf("TestName = %q", result.TestName)
	}
	// x and y have similar means, so p-value should be relatively high
	if result.PValue < 0 || result.PValue > 1 {
		t.Errorf("PValue = %f, should be in [0,1]", result.PValue)
	}
}

func TestANOVA(t *testing.T) {
	df := dataframe.New(
		series.New([]float64{1, 2, 3, 10, 11, 12}, series.Float, "value"),
		series.New([]string{"A", "A", "A", "B", "B", "B"}, series.String, "group"),
	)
	result, err := ANOVA(&df, "value", "group")
	if err != nil {
		t.Fatalf("ANOVA() error = %v", err)
	}
	// Groups have very different means, should be significant
	if result.PValue > 0.05 {
		t.Errorf("ANOVA PValue = %f, expected < 0.05 for distinct groups", result.PValue)
	}
	if !result.Significant {
		t.Error("ANOVA should be significant for distinct groups")
	}
}

func TestWithColumns(t *testing.T) {
	df := testDF()
	stats, err := Summary(df, WithColumns("x"))
	if err != nil {
		t.Fatalf("Summary(WithColumns) error = %v", err)
	}
	if len(stats) != 1 {
		t.Errorf("got %d stats, want 1 (only x)", len(stats))
	}
}
