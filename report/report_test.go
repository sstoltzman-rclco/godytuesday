package report

import (
	"bytes"
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// testDF returns a small DataFrame with mixed column types suitable for all
// report sections.
func testDF() *dataframe.DataFrame {
	df := dataframe.New(
		series.New([]float64{1, 2, 3, 4, 5}, series.Float, "x"),
		series.New([]float64{10, 20, 30, 40, 50}, series.Float, "y"),
		series.New([]string{"a", "b", "a", "c", "b"}, series.String, "label"),
	)
	return &df
}

// testDFWithNA returns a DataFrame that has a NaN, exercising the missing-values
// section.
func testDFWithNA() *dataframe.DataFrame {
	df := dataframe.New(
		series.New([]float64{1, math.NaN(), 3}, series.Float, "x"),
		series.New([]string{"foo", "bar", ""}, series.String, "label"),
	)
	return &df
}

// ─── AutoEDA ──────────────────────────────────────────────────────────────────

// TestAutoEDA_GeneratesAllSections verifies that AutoEDA produces a Report
// containing the five canonical sections in order.
func TestAutoEDA_GeneratesAllSections(t *testing.T) {
	df := testDF()
	r, err := AutoEDA(context.Background(), df, "Test EDA")
	if err != nil {
		t.Fatalf("AutoEDA() error = %v", err)
	}

	if r.Title != "Test EDA" {
		t.Errorf("Title = %q, want %q", r.Title, "Test EDA")
	}

	wantTypes := []SectionType{
		SectionOverview,
		SectionSummaryStats,
		SectionDistributions,
		SectionCorrelations,
		SectionMissingValues,
	}
	if len(r.Sections) != len(wantTypes) {
		t.Fatalf("len(Sections) = %d, want %d", len(r.Sections), len(wantTypes))
	}
	for i, want := range wantTypes {
		if r.Sections[i].Type != want {
			t.Errorf("Sections[%d].Type = %d, want %d", i, r.Sections[i].Type, want)
		}
	}
}

// TestAutoEDA_DefaultTitle verifies that an empty title falls back to the
// default "Exploratory Data Analysis".
func TestAutoEDA_DefaultTitle(t *testing.T) {
	df := testDF()
	r, err := AutoEDA(context.Background(), df, "")
	if err != nil {
		t.Fatalf("AutoEDA() error = %v", err)
	}
	if r.Title != "Exploratory Data Analysis" {
		t.Errorf("Title = %q, want default", r.Title)
	}
}

// TestAutoEDA_NilDataFrame verifies that a nil df returns an error.
func TestAutoEDA_NilDataFrame(t *testing.T) {
	_, err := AutoEDA(context.Background(), nil, "title")
	if err == nil {
		t.Error("expected error for nil DataFrame, got nil")
	}
}

// TestAutoEDA_OverviewPayload inspects the OverviewPayload content.
func TestAutoEDA_OverviewPayload(t *testing.T) {
	df := testDF()
	r, err := AutoEDA(context.Background(), df, "Overview Check")
	if err != nil {
		t.Fatalf("AutoEDA() error = %v", err)
	}

	p, ok := r.Sections[0].Content.(OverviewPayload)
	if !ok {
		t.Fatal("Sections[0].Content is not OverviewPayload")
	}
	if p.Rows != 5 {
		t.Errorf("Rows = %d, want 5", p.Rows)
	}
	if p.Cols != 3 {
		t.Errorf("Cols = %d, want 3", p.Cols)
	}
	if len(p.Columns) != 3 {
		t.Errorf("len(Columns) = %d, want 3", len(p.Columns))
	}
}

// ─── ReportBuilder fluent API ─────────────────────────────────────────────────

// TestReportBuilder_FluentAPI verifies that chained Add* calls accumulate
// sections in the correct order and Build() returns a valid Report.
func TestReportBuilder_FluentAPI(t *testing.T) {
	df := testDF()
	ctx := context.Background()

	r, err := NewReportBuilder("Fluent Test").
		AddOverview(df).
		AddSummaryStats(df).
		AddDistributions(df).
		AddCorrelations(df).
		AddMissingValues(df).
		Build(ctx)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if r.Title != "Fluent Test" {
		t.Errorf("Title = %q, want %q", r.Title, "Fluent Test")
	}
	if len(r.Sections) != 5 {
		t.Errorf("len(Sections) = %d, want 5", len(r.Sections))
	}
}

// TestReportBuilder_AddTable verifies the AddTable method.
func TestReportBuilder_AddTable(t *testing.T) {
	df := testDF()
	ctx := context.Background()

	r, err := NewReportBuilder("Table Test").
		AddTable("My Custom Table", df).
		Build(ctx)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if len(r.Sections) != 1 {
		t.Fatalf("len(Sections) = %d, want 1", len(r.Sections))
	}
	sec := r.Sections[0]
	if sec.Type != SectionTable {
		t.Errorf("Type = %d, want SectionTable", sec.Type)
	}
	if sec.Title != "My Custom Table" {
		t.Errorf("Title = %q, want %q", sec.Title, "My Custom Table")
	}
	if _, ok := sec.Content.(*dataframe.DataFrame); !ok {
		t.Error("Content is not *dataframe.DataFrame")
	}
}

// TestReportBuilder_EmptyTitleError verifies that Build returns an error when
// the title is empty.
func TestReportBuilder_EmptyTitleError(t *testing.T) {
	_, err := NewReportBuilder("").Build(context.Background())
	if err == nil {
		t.Error("expected error for empty title, got nil")
	}
}

// TestReportBuilder_WithMaxTableRows verifies that the option is accepted
// without error.
func TestReportBuilder_WithMaxTableRows(t *testing.T) {
	df := testDF()
	r, err := NewReportBuilder("MaxRows", WithMaxTableRows(10)).
		AddTable("t", df).
		Build(context.Background())
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if len(r.Sections) != 1 {
		t.Errorf("len(Sections) = %d, want 1", len(r.Sections))
	}
}

// ─── RenderHTML ───────────────────────────────────────────────────────────────

// TestRenderHTML_ProducesValidHTML verifies that the output starts and ends
// with the expected HTML skeleton markers.
func TestRenderHTML_ProducesValidHTML(t *testing.T) {
	df := testDF()
	r, err := AutoEDA(context.Background(), df, "HTML Test")
	if err != nil {
		t.Fatalf("AutoEDA() error = %v", err)
	}

	var buf bytes.Buffer
	if err := RenderHTML(r, &buf); err != nil {
		t.Fatalf("RenderHTML() error = %v", err)
	}

	got := buf.String()
	for _, want := range []string{
		"<!DOCTYPE html>",
		"<html",
		"</html>",
		"<head>",
		"</head>",
		"<body>",
		"</body>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

// TestRenderHTML_ContainsTitleAndSections verifies that the report title and
// section headings appear in the rendered HTML.
func TestRenderHTML_ContainsTitleAndSections(t *testing.T) {
	df := testDF()
	r, err := AutoEDA(context.Background(), df, "My Report")
	if err != nil {
		t.Fatalf("AutoEDA() error = %v", err)
	}

	var buf bytes.Buffer
	if err := RenderHTML(r, &buf); err != nil {
		t.Fatalf("RenderHTML() error = %v", err)
	}

	got := buf.String()
	for _, fragment := range []string{
		"My Report",
		"Overview",
		"Summary Statistics",
		"Distributions",
		"Correlations",
		"Missing Values",
	} {
		if !strings.Contains(got, fragment) {
			t.Errorf("rendered HTML missing %q", fragment)
		}
	}
}

// TestRenderHTML_TableSection verifies that AddTable data appears in the output.
func TestRenderHTML_TableSection(t *testing.T) {
	df := testDF()
	r, err := NewReportBuilder("Table HTML").
		AddTable("Special Table", df).
		Build(context.Background())
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	var buf bytes.Buffer
	if err := RenderHTML(r, &buf); err != nil {
		t.Fatalf("RenderHTML() error = %v", err)
	}

	got := buf.String()
	if !strings.Contains(got, "Special Table") {
		t.Error("rendered HTML missing table section title")
	}
	// Column headers should appear in the table.
	for _, col := range []string{"x", "y", "label"} {
		if !strings.Contains(got, "<th>"+col+"</th>") {
			t.Errorf("rendered HTML missing column header %q", col)
		}
	}
}

// TestRenderHTML_MissingValuesSection verifies missing-values data is rendered.
func TestRenderHTML_MissingValuesSection(t *testing.T) {
	df := testDFWithNA()
	r, err := AutoEDA(context.Background(), df, "NA Report")
	if err != nil {
		t.Fatalf("AutoEDA() error = %v", err)
	}

	var buf bytes.Buffer
	if err := RenderHTML(r, &buf); err != nil {
		t.Fatalf("RenderHTML() error = %v", err)
	}

	got := buf.String()
	if !strings.Contains(got, "Missing Values") {
		t.Error("rendered HTML missing 'Missing Values' section")
	}
}

// ─── SaveHTML ─────────────────────────────────────────────────────────────────

// TestSaveHTML_CreatesFile verifies that SaveHTML writes a non-empty file.
func TestSaveHTML_CreatesFile(t *testing.T) {
	df := testDF()
	r, err := AutoEDA(context.Background(), df, "Save Test")
	if err != nil {
		t.Fatalf("AutoEDA() error = %v", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "report.html")

	if err := SaveHTML(r, path); err != nil {
		t.Fatalf("SaveHTML() error = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat(%q) error = %v", path, err)
	}
	if info.Size() == 0 {
		t.Error("saved HTML file is empty")
	}
}

// TestSaveHTML_FileContentsValid verifies the file content is valid HTML.
func TestSaveHTML_FileContentsValid(t *testing.T) {
	df := testDF()
	r, err := AutoEDA(context.Background(), df, "Valid HTML")
	if err != nil {
		t.Fatalf("AutoEDA() error = %v", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "out.html")
	if err := SaveHTML(r, path); err != nil {
		t.Fatalf("SaveHTML() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	contents := string(data)
	for _, want := range []string{"<!DOCTYPE html>", "Valid HTML", "</html>"} {
		if !strings.Contains(contents, want) {
			t.Errorf("file missing %q", want)
		}
	}
}

// TestSaveHTML_InvalidPath verifies that SaveHTML returns an error for a bad path.
func TestSaveHTML_InvalidPath(t *testing.T) {
	df := testDF()
	r, err := AutoEDA(context.Background(), df, "Bad Path")
	if err != nil {
		t.Fatalf("AutoEDA() error = %v", err)
	}

	err = SaveHTML(r, "/nonexistent/directory/report.html")
	if err == nil {
		t.Error("expected error for invalid path, got nil")
	}
}
