package pipeline

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"

	"github.com/sstoltzman-rclco/godytuesday/clean"
)

// testDF returns a small DataFrame with numeric and string columns.
func testDF() *dataframe.DataFrame {
	df := dataframe.New(
		series.New([]float64{3, 1, 4, 1, 5, 9, 2, 6}, series.Float, "score"),
		series.New([]float64{10, 20, 30, 40, 50, 60, 70, 80}, series.Float, "value"),
		series.New([]string{"c", "a", "d", "a", "e", "i", "b", "f"}, series.String, "label"),
	)
	return &df
}

// testDFWithNA returns a DataFrame that has a NaN in the score column.
func testDFWithNA() *dataframe.DataFrame {
	df := dataframe.New(
		series.New([]float64{1, math.NaN(), 3, 4}, series.Float, "score"),
		series.New([]float64{10, 20, 30, 40}, series.Float, "value"),
		series.New([]string{"a", "b", "c", "d"}, series.String, "label"),
	)
	return &df
}

// TestPipelineRun_MultipleStepsChained verifies that several steps can be wired
// together and that the final DataFrame reflects all transformations.
func TestPipelineRun_MultipleStepsChained(t *testing.T) {
	df := testDF()

	p := New("multi-step").
		Then(DropNAStep()).
		Then(SelectColumnsStep("score", "value")).
		Then(SortStep("score", true))

	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// SelectColumns should have kept only two columns.
	if res.Final.Ncol() != 2 {
		t.Errorf("Ncol = %d, want 2", res.Final.Ncol())
	}

	// SortStep ascending: first row must have the minimum score (1).
	firstScore := res.Final.Col("score").Val(0).(float64)
	if math.Abs(firstScore-1.0) > 0.001 {
		t.Errorf("first score after ascending sort = %f, want 1", firstScore)
	}
}

// TestDropNAStep confirms that rows containing NaN are removed.
func TestDropNAStep(t *testing.T) {
	df := testDFWithNA()

	p := New("dropna").Then(DropNAStep())
	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.Final.Nrow() != 3 {
		t.Errorf("Nrow = %d, want 3 (one NaN row dropped)", res.Final.Nrow())
	}
}

// TestDropNAStep_SpecificColumn confirms that DropNA on a specific column only
// drops rows that are NA in that column and leaves others intact.
func TestDropNAStep_SpecificColumn(t *testing.T) {
	df := testDFWithNA()

	p := New("dropna-col").Then(DropNAStep("score"))
	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.Final.Nrow() != 3 {
		t.Errorf("Nrow = %d, want 3", res.Final.Nrow())
	}
}

// TestNormalizeStep verifies MinMax normalisation produces values in [0, 1].
func TestNormalizeStep(t *testing.T) {
	df := testDF()

	p := New("normalize").Then(NormalizeStep(clean.NormMinMax, "score"))
	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	col := res.Final.Col("score")
	for i := 0; i < col.Len(); i++ {
		v := col.Val(i).(float64)
		if v < -0.001 || v > 1.001 {
			t.Errorf("row %d: normalised score = %f, out of [0,1]", i, v)
		}
	}
}

// TestSelectColumnsStep verifies that only the requested columns are kept.
func TestSelectColumnsStep(t *testing.T) {
	df := testDF()

	p := New("select").Then(SelectColumnsStep("score", "label"))
	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	names := res.Final.Names()
	if len(names) != 2 {
		t.Fatalf("Ncol = %d, want 2", len(names))
	}
	if names[0] != "score" || names[1] != "label" {
		t.Errorf("column names = %v, want [score label]", names)
	}
	// The "value" column must be gone.
	if res.Final.Col("value").Err == nil {
		t.Error("column 'value' should not exist after SelectColumns")
	}
}

// TestSelectColumnsStep_NonExistent confirms an error is returned for unknown columns.
func TestSelectColumnsStep_NonExistent(t *testing.T) {
	df := testDF()

	p := New("select-bad").Then(SelectColumnsStep("does_not_exist"))
	_, err := p.Run(context.Background(), df)
	if err == nil {
		t.Error("expected error for unknown column, got nil")
	}
}

// TestSortStep_Ascending confirms ascending sort order.
func TestSortStep_Ascending(t *testing.T) {
	df := testDF()

	p := New("sort-asc").Then(SortStep("score", true))
	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	col := res.Final.Col("score")
	for i := 1; i < col.Len(); i++ {
		prev := col.Val(i - 1).(float64)
		curr := col.Val(i).(float64)
		if prev > curr+0.0001 {
			t.Errorf("not sorted ascending at index %d: %f > %f", i, prev, curr)
		}
	}
}

// TestSortStep_Descending confirms descending sort order.
func TestSortStep_Descending(t *testing.T) {
	df := testDF()

	p := New("sort-desc").Then(SortStep("score", false))
	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	col := res.Final.Col("score")
	for i := 1; i < col.Len(); i++ {
		prev := col.Val(i - 1).(float64)
		curr := col.Val(i).(float64)
		if prev < curr-0.0001 {
			t.Errorf("not sorted descending at index %d: %f < %f", i, prev, curr)
		}
	}
}

// TestStepTimings verifies that StepTimings is populated for every named step.
func TestStepTimings(t *testing.T) {
	df := testDF()

	p := New("timing-test").
		Then(DropNAStep()).
		Then(SelectColumnsStep("score", "value")).
		Then(SortStep("score", true))

	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	expectedSteps := []string{
		"DropNA",
		"SelectColumns([score value])",
		"Sort(score,asc=true)",
	}
	for _, name := range expectedSteps {
		if _, ok := res.StepTimings[name]; !ok {
			t.Errorf("StepTimings missing entry for step %q", name)
		}
	}
	if len(res.StepTimings) != len(expectedSteps) {
		t.Errorf("StepTimings has %d entries, want %d", len(res.StepTimings), len(expectedSteps))
	}
	if res.Duration <= 0 {
		t.Error("total Duration should be positive")
	}
}

// TestContextCancellation verifies that a pre-cancelled context stops the pipeline.
func TestContextCancellation(t *testing.T) {
	df := testDF()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately before Run

	p := New("cancelled").
		ThenFunc("step1", func(ctx context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
			return df, nil
		})

	_, err := p.Run(ctx, df)
	if err == nil {
		t.Fatal("expected error from cancelled context, got nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled in error chain, got: %v", err)
	}
}

// TestThenFunc verifies the ThenFunc convenience wrapper.
func TestThenFunc(t *testing.T) {
	df := testDF()
	called := false

	p := New("thenfunc").
		ThenFunc("my-step", func(_ context.Context, d *dataframe.DataFrame) (*dataframe.DataFrame, error) {
			called = true
			return d, nil
		})

	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !called {
		t.Error("ThenFunc step was never called")
	}
	if res.Final.Nrow() != df.Nrow() {
		t.Errorf("Nrow = %d, want %d", res.Final.Nrow(), df.Nrow())
	}
}

// TestStepError verifies that an error returned by a step is propagated.
func TestStepError(t *testing.T) {
	df := testDF()
	boom := errors.New("step exploded")

	p := New("err-pipeline").
		ThenFunc("bad-step", func(_ context.Context, d *dataframe.DataFrame) (*dataframe.DataFrame, error) {
			return nil, boom
		})

	_, err := p.Run(context.Background(), df)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, boom) {
		t.Errorf("expected sentinel error in chain, got: %v", err)
	}
}

// TestEmptyPipeline verifies a pipeline with no steps returns the input unchanged.
func TestEmptyPipeline(t *testing.T) {
	df := testDF()

	p := New("empty")
	res, err := p.Run(context.Background(), df)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.Final.Nrow() != df.Nrow() || res.Final.Ncol() != df.Ncol() {
		t.Errorf("empty pipeline mutated the DataFrame: got %dx%d, want %dx%d",
			res.Final.Nrow(), res.Final.Ncol(), df.Nrow(), df.Ncol())
	}
}
