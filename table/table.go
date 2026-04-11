// Package table provides beautiful table rendering for DataFrames.
package table

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/go-gota/gota/dataframe"
)

// Style specifies the table visual style.
type Style int

const (
	StyleASCII   Style = iota // +----+----+
	StyleUnicode              // ┌────┬────┐
	StyleMarkdown             // | -- | -- |
	StyleCompact              // Minimal borders
)

// Alignment specifies column text alignment.
type Alignment int

const (
	AlignLeft Alignment = iota
	AlignCenter
	AlignRight
)

// Table is the table builder.
type Table struct {
	df       *dataframe.DataFrame
	style    Style
	maxRows  int
	columns  []string
	title    string
	aligns   map[string]Alignment
}

// New creates a new Table from a DataFrame.
func New(df *dataframe.DataFrame) *Table {
	return &Table{
		df:      df,
		style:   StyleUnicode,
		maxRows: 0,
		aligns:  make(map[string]Alignment),
	}
}

// Style sets the table rendering style.
func (t *Table) SetStyle(style Style) *Table {
	t.style = style
	return t
}

// MaxRows limits the number of displayed rows.
func (t *Table) MaxRows(n int) *Table {
	t.maxRows = n
	return t
}

// Columns selects specific columns to display.
func (t *Table) Columns(cols ...string) *Table {
	t.columns = cols
	return t
}

// Title sets the table title.
func (t *Table) Title(title string) *Table {
	t.title = title
	return t
}

// Align sets alignment for a specific column.
func (t *Table) Align(col string, align Alignment) *Table {
	t.aligns[col] = align
	return t
}

// String renders the table to a string.
func (t *Table) String() string {
	var buf strings.Builder
	t.Render(&buf)
	return buf.String()
}

// Render writes the table to the given writer.
func (t *Table) Render(w io.Writer) error {
	cols := t.columns
	if len(cols) == 0 {
		cols = t.df.Names()
	}

	nRows := t.df.Nrow()
	if t.maxRows > 0 && nRows > t.maxRows {
		nRows = t.maxRows
	}

	// Calculate column widths
	widths := make([]int, len(cols))
	for i, col := range cols {
		widths[i] = len(col)
	}
	for row := 0; row < nRows; row++ {
		for i, col := range cols {
			val := fmt.Sprintf("%v", t.df.Col(col).Val(row))
			if len(val) > widths[i] {
				widths[i] = len(val)
			}
		}
	}

	switch t.style {
	case StyleMarkdown:
		return t.renderMarkdown(w, cols, widths, nRows)
	case StyleASCII:
		return t.renderASCII(w, cols, widths, nRows)
	default:
		return t.renderUnicode(w, cols, widths, nRows)
	}
}

func (t *Table) renderUnicode(w io.Writer, cols []string, widths []int, nRows int) error {
	if t.title != "" {
		fmt.Fprintf(w, "  %s\n", t.title)
	}

	// Top border
	fmt.Fprint(w, "┌")
	for i, width := range widths {
		fmt.Fprint(w, strings.Repeat("─", width+2))
		if i < len(widths)-1 {
			fmt.Fprint(w, "┬")
		}
	}
	fmt.Fprintln(w, "┐")

	// Header
	fmt.Fprint(w, "│")
	for i, col := range cols {
		fmt.Fprintf(w, " %-*s │", widths[i], col)
	}
	fmt.Fprintln(w)

	// Header separator
	fmt.Fprint(w, "├")
	for i, width := range widths {
		fmt.Fprint(w, strings.Repeat("─", width+2))
		if i < len(widths)-1 {
			fmt.Fprint(w, "┼")
		}
	}
	fmt.Fprintln(w, "┤")

	// Data rows
	for row := 0; row < nRows; row++ {
		fmt.Fprint(w, "│")
		for i, col := range cols {
			val := fmt.Sprintf("%v", t.df.Col(col).Val(row))
			fmt.Fprintf(w, " %-*s │", widths[i], val)
		}
		fmt.Fprintln(w)
	}

	if t.maxRows > 0 && t.df.Nrow() > t.maxRows {
		fmt.Fprintf(w, "│ ... %d more rows%s│\n",
			t.df.Nrow()-t.maxRows,
			strings.Repeat(" ", totalWidth(widths)-15))
	}

	// Bottom border
	fmt.Fprint(w, "└")
	for i, width := range widths {
		fmt.Fprint(w, strings.Repeat("─", width+2))
		if i < len(widths)-1 {
			fmt.Fprint(w, "┴")
		}
	}
	fmt.Fprintln(w, "┘")

	return nil
}

func (t *Table) renderASCII(w io.Writer, cols []string, widths []int, nRows int) error {
	line := "+"
	for _, width := range widths {
		line += strings.Repeat("-", width+2) + "+"
	}

	if t.title != "" {
		fmt.Fprintf(w, "  %s\n", t.title)
	}
	fmt.Fprintln(w, line)

	fmt.Fprint(w, "|")
	for i, col := range cols {
		fmt.Fprintf(w, " %-*s |", widths[i], col)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, line)

	for row := 0; row < nRows; row++ {
		fmt.Fprint(w, "|")
		for i, col := range cols {
			val := fmt.Sprintf("%v", t.df.Col(col).Val(row))
			fmt.Fprintf(w, " %-*s |", widths[i], val)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, line)

	return nil
}

func (t *Table) renderMarkdown(w io.Writer, cols []string, widths []int, nRows int) error {
	if t.title != "" {
		fmt.Fprintf(w, "### %s\n\n", t.title)
	}

	// Header
	fmt.Fprint(w, "|")
	for i, col := range cols {
		fmt.Fprintf(w, " %-*s |", widths[i], col)
	}
	fmt.Fprintln(w)

	// Separator
	fmt.Fprint(w, "|")
	for _, width := range widths {
		fmt.Fprintf(w, " %s |", strings.Repeat("-", width))
	}
	fmt.Fprintln(w)

	// Rows
	for row := 0; row < nRows; row++ {
		fmt.Fprint(w, "|")
		for i, col := range cols {
			val := fmt.Sprintf("%v", t.df.Col(col).Val(row))
			fmt.Fprintf(w, " %-*s |", widths[i], val)
		}
		fmt.Fprintln(w)
	}

	return nil
}

// RenderHTML writes the table as an HTML table.
func (t *Table) RenderHTML(w io.Writer) error {
	cols := t.columns
	if len(cols) == 0 {
		cols = t.df.Names()
	}
	nRows := t.df.Nrow()
	if t.maxRows > 0 && nRows > t.maxRows {
		nRows = t.maxRows
	}

	fmt.Fprintln(w, `<table class="godytuesday-table">`)
	if t.title != "" {
		fmt.Fprintf(w, "  <caption>%s</caption>\n", t.title)
	}
	fmt.Fprintln(w, "  <thead><tr>")
	for _, col := range cols {
		fmt.Fprintf(w, "    <th>%s</th>\n", col)
	}
	fmt.Fprintln(w, "  </tr></thead>")
	fmt.Fprintln(w, "  <tbody>")
	for row := 0; row < nRows; row++ {
		fmt.Fprintln(w, "  <tr>")
		for _, col := range cols {
			fmt.Fprintf(w, "    <td>%v</td>\n", t.df.Col(col).Val(row))
		}
		fmt.Fprintln(w, "  </tr>")
	}
	fmt.Fprintln(w, "  </tbody>")
	fmt.Fprintln(w, "</table>")
	return nil
}

// Print renders a DataFrame to stdout as a Unicode table.
func Print(df *dataframe.DataFrame, opts ...TableOption) error {
	t := New(df)
	for _, opt := range opts {
		opt(t)
	}
	return t.Render(os.Stdout)
}

// TableOption configures Print behavior.
type TableOption func(*Table)

// WithTableStyle sets the table style.
func WithTableStyle(s Style) TableOption {
	return func(t *Table) { t.style = s }
}

// WithMaxRows limits displayed rows.
func WithMaxRows(n int) TableOption {
	return func(t *Table) { t.maxRows = n }
}

// WithTitle sets the table title.
func WithTitle(title string) TableOption {
	return func(t *Table) { t.title = title }
}

func totalWidth(widths []int) int {
	total := 1 // leading border
	for _, w := range widths {
		total += w + 3 // padding + border
	}
	return total
}
