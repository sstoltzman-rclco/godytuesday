package table

import (
	"strings"
	"testing"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

func testDF() *dataframe.DataFrame {
	df := dataframe.New(
		series.New([]string{"Alice", "Bob", "Charlie"}, series.String, "name"),
		series.New([]int{30, 25, 35}, series.Int, "age"),
		series.New([]string{"NYC", "LA", "Chicago"}, series.String, "city"),
	)
	return &df
}

func TestRenderUnicode(t *testing.T) {
	df := testDF()
	var buf strings.Builder
	New(df).Render(&buf)
	out := buf.String()

	if !strings.Contains(out, "Alice") {
		t.Error("output should contain 'Alice'")
	}
	if !strings.Contains(out, "┌") {
		t.Error("output should contain Unicode box characters")
	}
	if !strings.Contains(out, "name") {
		t.Error("output should contain header 'name'")
	}
}

func TestRenderASCII(t *testing.T) {
	df := testDF()
	var buf strings.Builder
	New(df).SetStyle(StyleASCII).Render(&buf)
	out := buf.String()

	if !strings.Contains(out, "+") {
		t.Error("ASCII style should use + for corners")
	}
}

func TestRenderMarkdown(t *testing.T) {
	df := testDF()
	var buf strings.Builder
	New(df).SetStyle(StyleMarkdown).Render(&buf)
	out := buf.String()

	if !strings.Contains(out, "| name") {
		t.Error("Markdown should use | for columns")
	}
	if !strings.Contains(out, "---") {
		t.Error("Markdown should have --- separator")
	}
}

func TestRenderHTML(t *testing.T) {
	df := testDF()
	var buf strings.Builder
	New(df).RenderHTML(&buf)
	out := buf.String()

	if !strings.Contains(out, "<table") {
		t.Error("should contain <table> tag")
	}
	if !strings.Contains(out, "<th>name</th>") {
		t.Error("should contain header cells")
	}
	if !strings.Contains(out, "Alice") {
		t.Error("should contain data values")
	}
}

func TestMaxRows(t *testing.T) {
	df := testDF()
	var buf strings.Builder
	New(df).MaxRows(2).Render(&buf)
	out := buf.String()

	if strings.Contains(out, "Charlie") {
		t.Error("should not contain 3rd row with MaxRows(2)")
	}
	if !strings.Contains(out, "more rows") {
		t.Error("should show 'more rows' indicator")
	}
}

func TestTitle(t *testing.T) {
	df := testDF()
	var buf strings.Builder
	New(df).Title("Test Table").Render(&buf)
	out := buf.String()

	if !strings.Contains(out, "Test Table") {
		t.Error("should contain title")
	}
}

func TestColumns(t *testing.T) {
	df := testDF()
	var buf strings.Builder
	New(df).Columns("name", "age").Render(&buf)
	out := buf.String()

	if strings.Contains(out, "city") {
		t.Error("should not contain 'city' when not in selected columns")
	}
}

func TestPrint(t *testing.T) {
	df := testDF()
	// Just verify it doesn't panic
	var buf strings.Builder
	tbl := New(df)
	tbl.Render(&buf)
	if buf.Len() == 0 {
		t.Error("output should not be empty")
	}
}
