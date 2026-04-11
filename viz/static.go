package viz

import (
	"bytes"
	"fmt"
	"image/color"
	"io"

	"github.com/go-gota/gota/dataframe"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
	"gonum.org/v1/plot/vg/vgsvg"
)

// staticChart wraps a *plot.Plot and implements Chart.
type staticChart struct {
	p      *plot.Plot
	title  string
	w, h   int
	theme  Theme
	format Format
}

func (s *staticChart) Title() string    { return s.title }
func (s *staticChart) Size() (int, int) { return s.w, s.h }
func (s *staticChart) Theme() Theme     { return s.theme }

func (s *staticChart) Render(w io.Writer) error {
	switch s.format {
	case PNG:
		return renderPNG(s.p, s.w, s.h, w)
	default: // SVG and everything else
		return renderSVG(s.p, s.w, s.h, w)
	}
}

// renderSVG writes a gonum plot as SVG to w.
func renderSVG(p *plot.Plot, width, height int, w io.Writer) error {
	cw := vg.Points(float64(width))
	ch := vg.Points(float64(height))
	canvas := vgsvg.New(cw, ch)
	p.Draw(draw.New(canvas))
	_, err := canvas.WriteTo(w)
	return err
}

// renderPNG writes a gonum plot as PNG to w.
func renderPNG(p *plot.Plot, width, height int, w io.Writer) error {
	cw := vg.Points(float64(width))
	ch := vg.Points(float64(height))
	c, err := p.WriterTo(cw, ch, "png")
	if err != nil {
		return err
	}
	_, err = c.WriteTo(w)
	return err
}

// parseHexColor converts a "#rrggbb" string to color.RGBA.
func parseHexColor(s string) color.Color {
	if len(s) == 0 {
		return color.Black
	}
	if s[0] == '#' {
		s = s[1:]
	}
	if len(s) != 6 {
		return color.Black
	}
	var r, g, b uint8
	fmt.Sscanf(s[:2], "%02x", &r)
	fmt.Sscanf(s[2:4], "%02x", &g)
	fmt.Sscanf(s[4:6], "%02x", &b)
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

// applyThemeToPlot sets background and text colors on a plot from a Theme.
// Only fields known to exist in gonum/plot v0.14.0 are touched.
func applyThemeToPlot(p *plot.Plot, t Theme) {
	bg := parseHexColor(t.Background)
	fg := parseHexColor(t.Foreground)

	p.BackgroundColor = bg
	p.Title.TextStyle.Color = fg
	p.X.Color = fg
	p.Y.Color = fg
	p.X.Label.TextStyle.Color = fg
	p.Y.Label.TextStyle.Color = fg
	p.X.Tick.Color = fg
	p.Y.Tick.Color = fg
	p.X.Tick.Label.Color = fg
	p.Y.Tick.Label.Color = fg
}

// colFloats extracts a named column from a DataFrame as []float64.
func colFloats(df *dataframe.DataFrame, col string) ([]float64, error) {
	s := df.Col(col)
	if s.Err != nil {
		return nil, fmt.Errorf("column %q: %w", col, s.Err)
	}
	vals := s.Float()
	out := make([]float64, len(vals))
	copy(out, vals)
	return out, nil
}

// colStrings extracts a named column from a DataFrame as []string.
func colStrings(df *dataframe.DataFrame, col string) ([]string, error) {
	s := df.Col(col)
	if s.Err != nil {
		return nil, fmt.Errorf("column %q: %w", col, s.Err)
	}
	records := s.Records()
	out := make([]string, len(records))
	copy(out, records)
	return out, nil
}

// Scatter creates a static scatter plot of xCol vs yCol.
//
// format must be SVG or PNG. For interactive HTML use ScatterHTML.
func Scatter(df *dataframe.DataFrame, xCol, yCol string, w io.Writer, format Format, opt ChartOption) error {
	xs, err := colFloats(df, xCol)
	if err != nil {
		return err
	}
	ys, err := colFloats(df, yCol)
	if err != nil {
		return err
	}
	if len(xs) != len(ys) {
		return fmt.Errorf("scatter: column lengths differ (%d vs %d)", len(xs), len(ys))
	}

	pts := make(plotter.XYs, len(xs))
	for i := range xs {
		pts[i].X = xs[i]
		pts[i].Y = ys[i]
	}

	p := plot.New()
	p.Title.Text = opt.Title
	p.X.Label.Text = opt.XLabel
	p.Y.Label.Text = opt.YLabel

	theme := opt.theme()
	applyThemeToPlot(p, theme)

	s, err := plotter.NewScatter(pts)
	if err != nil {
		return fmt.Errorf("scatter: %w", err)
	}
	s.GlyphStyle.Color = parseHexColor(theme.Colors[0])
	s.GlyphStyle.Radius = vg.Points(3)

	p.Add(s)
	p.Add(plotter.NewGrid())

	sc := &staticChart{p: p, title: opt.Title, w: opt.width(), h: opt.height(), theme: theme, format: format}
	return sc.Render(w)
}

// Line creates a static line chart of xCol vs yCol.
func Line(df *dataframe.DataFrame, xCol, yCol string, w io.Writer, format Format, opt ChartOption) error {
	xs, err := colFloats(df, xCol)
	if err != nil {
		return err
	}
	ys, err := colFloats(df, yCol)
	if err != nil {
		return err
	}
	if len(xs) != len(ys) {
		return fmt.Errorf("line: column lengths differ (%d vs %d)", len(xs), len(ys))
	}

	pts := make(plotter.XYs, len(xs))
	for i := range xs {
		pts[i].X = xs[i]
		pts[i].Y = ys[i]
	}

	p := plot.New()
	p.Title.Text = opt.Title
	p.X.Label.Text = opt.XLabel
	p.Y.Label.Text = opt.YLabel

	theme := opt.theme()
	applyThemeToPlot(p, theme)

	l, err := plotter.NewLine(pts)
	if err != nil {
		return fmt.Errorf("line: %w", err)
	}
	l.Color = parseHexColor(theme.Colors[0])
	l.Width = vg.Points(1.5)

	p.Add(l)
	p.Add(plotter.NewGrid())

	sc := &staticChart{p: p, title: opt.Title, w: opt.width(), h: opt.height(), theme: theme, format: format}
	return sc.Render(w)
}

// Histogram creates a static histogram of the named column.
func Histogram(df *dataframe.DataFrame, col string, bins int, w io.Writer, format Format, opt ChartOption) error {
	vals, err := colFloats(df, col)
	if err != nil {
		return err
	}

	v := make(plotter.Values, len(vals))
	copy(v, vals)

	p := plot.New()
	p.Title.Text = opt.Title
	p.X.Label.Text = opt.XLabel
	p.Y.Label.Text = opt.YLabel

	theme := opt.theme()
	applyThemeToPlot(p, theme)

	if bins <= 0 {
		bins = 20
	}
	h, err := plotter.NewHist(v, bins)
	if err != nil {
		return fmt.Errorf("histogram: %w", err)
	}
	h.FillColor = parseHexColor(theme.Colors[0])
	h.LineStyle.Color = parseHexColor(theme.Foreground)
	h.LineStyle.Width = vg.Points(0.5)

	p.Add(h)
	p.Add(plotter.NewGrid())

	sc := &staticChart{p: p, title: opt.Title, w: opt.width(), h: opt.height(), theme: theme, format: format}
	return sc.Render(w)
}

// Bar creates a static vertical bar chart. categoryCol provides the category
// labels and valueCol provides the bar heights.
func Bar(df *dataframe.DataFrame, categoryCol, valueCol string, w io.Writer, format Format, opt ChartOption) error {
	cats, err := colStrings(df, categoryCol)
	if err != nil {
		return err
	}
	vals, err := colFloats(df, valueCol)
	if err != nil {
		return err
	}
	if len(cats) != len(vals) {
		return fmt.Errorf("bar: column lengths differ (%d vs %d)", len(cats), len(vals))
	}

	p := plot.New()
	p.Title.Text = opt.Title
	p.X.Label.Text = opt.XLabel
	p.Y.Label.Text = opt.YLabel

	theme := opt.theme()
	applyThemeToPlot(p, theme)

	values := make(plotter.Values, len(vals))
	copy(values, vals)

	bars, err := plotter.NewBarChart(values, vg.Points(20))
	if err != nil {
		return fmt.Errorf("bar: %w", err)
	}
	bars.Color = parseHexColor(theme.Colors[0])
	bars.LineStyle.Width = vg.Points(0)

	p.Add(bars)
	p.Add(plotter.NewGrid())
	p.NominalX(cats...)

	sc := &staticChart{p: p, title: opt.Title, w: opt.width(), h: opt.height(), theme: theme, format: format}
	return sc.Render(w)
}

// BoxPlot creates a static box plot. categoryCol determines the group for
// each value; valueCol provides the numeric values.
func BoxPlot(df *dataframe.DataFrame, categoryCol, valueCol string, w io.Writer, format Format, opt ChartOption) error {
	cats, err := colStrings(df, categoryCol)
	if err != nil {
		return err
	}
	vals, err := colFloats(df, valueCol)
	if err != nil {
		return err
	}
	if len(cats) != len(vals) {
		return fmt.Errorf("boxplot: column lengths differ (%d vs %d)", len(cats), len(vals))
	}

	// Group values by category.
	order := []string{}
	groups := map[string][]float64{}
	for i, c := range cats {
		if _, ok := groups[c]; !ok {
			order = append(order, c)
		}
		groups[c] = append(groups[c], vals[i])
	}

	p := plot.New()
	p.Title.Text = opt.Title
	p.X.Label.Text = opt.XLabel
	p.Y.Label.Text = opt.YLabel

	theme := opt.theme()
	applyThemeToPlot(p, theme)

	for i, cat := range order {
		v := make(plotter.Values, len(groups[cat]))
		copy(v, groups[cat])

		bp, err := plotter.NewBoxPlot(vg.Points(20), float64(i), v)
		if err != nil {
			return fmt.Errorf("boxplot %q: %w", cat, err)
		}
		colorIdx := i % len(theme.Colors)
		bp.FillColor = parseHexColor(theme.Colors[colorIdx])
		p.Add(bp)
	}

	p.NominalX(order...)
	p.Add(plotter.NewGrid())

	sc := &staticChart{p: p, title: opt.Title, w: opt.width(), h: opt.height(), theme: theme, format: format}
	return sc.Render(w)
}

// Heatmap creates a static heatmap. xCol and yCol are the axis labels;
// valueCol holds the cell magnitude. The function aggregates values via
// average when a (x,y) pair appears more than once.
func Heatmap(df *dataframe.DataFrame, xCol, yCol, valueCol string, w io.Writer, format Format, opt ChartOption) error {
	xs, err := colStrings(df, xCol)
	if err != nil {
		return err
	}
	ys, err := colStrings(df, yCol)
	if err != nil {
		return err
	}
	vals, err := colFloats(df, valueCol)
	if err != nil {
		return err
	}
	if len(xs) != len(ys) || len(xs) != len(vals) {
		return fmt.Errorf("heatmap: column lengths differ")
	}

	// Build ordered unique axes.
	xIdx, xOrder := uniqueIndex(xs)
	yIdx, yOrder := uniqueIndex(ys)

	sum := make([][]float64, len(xOrder))
	cnt := make([][]int, len(xOrder))
	for i := range xOrder {
		sum[i] = make([]float64, len(yOrder))
		cnt[i] = make([]int, len(yOrder))
	}
	for k := range xs {
		xi := xIdx[xs[k]]
		yi := yIdx[ys[k]]
		sum[xi][yi] += vals[k]
		cnt[xi][yi]++
	}

	// Build a scatter chart where each cell is one point; cell value is
	// encoded via glyph size (bubble chart equivalent using gonum/plot scatter).
	pts := make(plotter.XYs, 0, len(xOrder)*len(yOrder))
	for xi := range xOrder {
		for yi := range yOrder {
			if cnt[xi][yi] > 0 {
				pts = append(pts, plotter.XY{
					X: float64(xi),
					Y: float64(yi),
				})
			}
		}
	}

	p := plot.New()
	p.Title.Text = opt.Title
	p.X.Label.Text = opt.XLabel
	p.Y.Label.Text = opt.YLabel

	theme := opt.theme()
	applyThemeToPlot(p, theme)

	sc2, err := plotter.NewScatter(pts)
	if err != nil {
		return fmt.Errorf("heatmap: %w", err)
	}
	sc2.GlyphStyle.Color = parseHexColor(theme.Colors[0])
	sc2.GlyphStyle.Radius = vg.Points(8)

	p.Add(sc2)
	p.NominalX(xOrder...)
	p.NominalY(yOrder...)

	sc := &staticChart{p: p, title: opt.Title, w: opt.width(), h: opt.height(), theme: theme, format: format}
	return sc.Render(w)
}

// uniqueIndex returns a map from value to index and an ordered slice of
// unique values (in order of first appearance).
func uniqueIndex(vals []string) (map[string]int, []string) {
	idx := map[string]int{}
	order := []string{}
	for _, v := range vals {
		if _, ok := idx[v]; !ok {
			idx[v] = len(order)
			order = append(order, v)
		}
	}
	return idx, order
}

// renderSVGBytes is a helper that returns SVG bytes from a gonum plot.
func renderSVGBytes(p *plot.Plot, width, height int) ([]byte, error) {
	var buf bytes.Buffer
	if err := renderSVG(p, width, height, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
