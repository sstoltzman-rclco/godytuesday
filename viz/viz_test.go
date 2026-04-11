package viz

import (
	"bytes"
	"strings"
	"testing"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

func testDF() *dataframe.DataFrame {
	df := dataframe.New(
		series.New([]float64{1, 2, 3, 4, 5}, series.Float, "x"),
		series.New([]float64{2, 4, 5, 4, 5}, series.Float, "y"),
		series.New([]string{"a", "b", "a", "b", "a"}, series.String, "cat"),
	)
	return &df
}

func TestScatterSVG(t *testing.T) {
	df := testDF()
	var buf bytes.Buffer
	opt := ChartOption{Title: "Test Scatter"}
	err := Scatter(df, "x", "y", &buf, SVG, opt)
	if err != nil {
		t.Fatalf("Scatter(SVG) error = %v", err)
	}
	if buf.Len() < 100 {
		t.Errorf("SVG output too short: %d bytes", buf.Len())
	}
}

func TestLineSVG(t *testing.T) {
	df := testDF()
	var buf bytes.Buffer
	opt := ChartOption{Title: "Test Line"}
	err := Line(df, "x", "y", &buf, SVG, opt)
	if err != nil {
		t.Fatalf("Line(SVG) error = %v", err)
	}
	if buf.Len() < 100 {
		t.Errorf("output too short: %d bytes", buf.Len())
	}
}

func TestHistogramSVG(t *testing.T) {
	df := testDF()
	var buf bytes.Buffer
	opt := ChartOption{Title: "Test Histogram"}
	err := Histogram(df, "x", 3, &buf, SVG, opt)
	if err != nil {
		t.Fatalf("Histogram(SVG) error = %v", err)
	}
	if buf.Len() < 100 {
		t.Errorf("output too short: %d bytes", buf.Len())
	}
}

func TestScatterHTML(t *testing.T) {
	df := testDF()
	var buf bytes.Buffer
	opt := ChartOption{Title: "Test Scatter"}
	err := ScatterHTML(df, "x", "y", &buf, opt)
	if err != nil {
		t.Fatalf("ScatterHTML() error = %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "echarts") {
		t.Error("HTML output should contain echarts reference")
	}
}

func TestLineHTML(t *testing.T) {
	df := testDF()
	var buf bytes.Buffer
	opt := ChartOption{Title: "Test Line"}
	err := LineHTML(df, "x", "y", &buf, opt)
	if err != nil {
		t.Fatalf("LineHTML() error = %v", err)
	}
	if buf.Len() < 100 {
		t.Errorf("output too short: %d bytes", buf.Len())
	}
}

func TestHistogramHTML(t *testing.T) {
	df := testDF()
	var buf bytes.Buffer
	opt := ChartOption{Title: "Test Histogram"}
	err := HistogramHTML(df, "x", 3, &buf, opt)
	if err != nil {
		t.Fatalf("HistogramHTML() error = %v", err)
	}
	if buf.Len() < 100 {
		t.Errorf("output too short: %d bytes", buf.Len())
	}
}

func TestBarHTML(t *testing.T) {
	df := testDF()
	var buf bytes.Buffer
	opt := ChartOption{Title: "Test Bar"}
	err := BarHTML(df, "cat", "y", &buf, opt)
	if err != nil {
		t.Fatalf("BarHTML() error = %v", err)
	}
	if buf.Len() < 100 {
		t.Errorf("output too short: %d bytes", buf.Len())
	}
}

func TestComputeBins(t *testing.T) {
	vals := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	labels, counts := computeBins(vals, 5)
	if len(labels) != 5 {
		t.Errorf("bins = %d, want 5", len(labels))
	}
	total := 0
	for _, c := range counts {
		total += c
	}
	if total != 10 {
		t.Errorf("total count = %d, want 10", total)
	}
}

func TestChartOptionDefaults(t *testing.T) {
	opt := ChartOption{}
	if opt.width() != 800 {
		t.Errorf("default width = %d, want 800", opt.width())
	}
	if opt.height() != 500 {
		t.Errorf("default height = %d, want 500", opt.height())
	}
}
