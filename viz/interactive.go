package viz

import (
	"fmt"
	"io"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/go-gota/gota/dataframe"
)

func globalOpts(opt ChartOption) []charts.GlobalOpts {
	gopts := []charts.GlobalOpts{
		charts.WithTitleOpts(opts.Title{Title: opt.Title}),
		charts.WithInitializationOpts(opts.Initialization{
			Width:  fmt.Sprintf("%dpx", opt.width()),
			Height: fmt.Sprintf("%dpx", opt.height()),
		}),
	}
	theme := opt.theme()
	if theme.Name == "dark" {
		gopts = append(gopts, charts.WithInitializationOpts(opts.Initialization{Theme: "dark"}))
	}
	return gopts
}

// ScatterHTML renders an interactive scatter plot to w as an HTML page.
func ScatterHTML(df *dataframe.DataFrame, xCol, yCol string, w io.Writer, opt ChartOption) error {
	xs, err := colFloats(df, xCol)
	if err != nil {
		return err
	}
	ys, err := colFloats(df, yCol)
	if err != nil {
		return err
	}
	n := len(xs)
	if len(ys) < n {
		n = len(ys)
	}

	scatter := charts.NewScatter()
	scatter.SetGlobalOptions(globalOpts(opt)...)

	items := make([]opts.ScatterData, n)
	for i := 0; i < n; i++ {
		items[i] = opts.ScatterData{Value: [2]interface{}{xs[i], ys[i]}}
	}
	scatter.SetXAxis(nil).AddSeries(yCol, items)

	page := components.NewPage()
	page.AddCharts(scatter)
	return page.Render(w)
}

// LineHTML renders an interactive line chart to w as an HTML page.
func LineHTML(df *dataframe.DataFrame, xCol, yCol string, w io.Writer, opt ChartOption) error {
	xs, err := colFloats(df, xCol)
	if err != nil {
		return err
	}
	ys, err := colFloats(df, yCol)
	if err != nil {
		return err
	}
	n := len(xs)
	if len(ys) < n {
		n = len(ys)
	}

	line := charts.NewLine()
	line.SetGlobalOptions(globalOpts(opt)...)

	xLabels := make([]string, n)
	for i := 0; i < n; i++ {
		xLabels[i] = fmt.Sprintf("%.4g", xs[i])
	}
	items := make([]opts.LineData, n)
	for i := 0; i < n; i++ {
		items[i] = opts.LineData{Value: ys[i]}
	}
	line.SetXAxis(xLabels).AddSeries(yCol, items)

	page := components.NewPage()
	page.AddCharts(line)
	return page.Render(w)
}

// HistogramHTML renders an interactive histogram as an HTML page.
func HistogramHTML(df *dataframe.DataFrame, col string, bins int, w io.Writer, opt ChartOption) error {
	vals, err := colFloats(df, col)
	if err != nil {
		return err
	}
	if bins <= 0 {
		bins = 20
	}

	xLabels, counts := computeBins(vals, bins)

	bar := charts.NewBar()
	bar.SetGlobalOptions(globalOpts(opt)...)

	items := make([]opts.BarData, len(counts))
	for i, c := range counts {
		items[i] = opts.BarData{Value: c}
	}
	bar.SetXAxis(xLabels).AddSeries(col, items)

	page := components.NewPage()
	page.AddCharts(bar)
	return page.Render(w)
}

// computeBins partitions vals into n equal-width bins.
func computeBins(vals []float64, n int) ([]string, []int) {
	if len(vals) == 0 || n <= 0 {
		return nil, nil
	}
	min, max := vals[0], vals[0]
	for _, v := range vals[1:] {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	if max == min {
		max = min + 1
	}
	width := (max - min) / float64(n)
	counts := make([]int, n)
	for _, v := range vals {
		idx := int((v - min) / width)
		if idx >= n {
			idx = n - 1
		}
		counts[idx]++
	}
	labels := make([]string, n)
	for i := range labels {
		lo := min + float64(i)*width
		hi := lo + width
		labels[i] = fmt.Sprintf("%.3g-%.3g", lo, hi)
	}
	return labels, counts
}

// BarHTML renders an interactive bar chart as an HTML page.
func BarHTML(df *dataframe.DataFrame, categoryCol, valueCol string, w io.Writer, opt ChartOption) error {
	cats, err := colStrings(df, categoryCol)
	if err != nil {
		return err
	}
	vals, err := colFloats(df, valueCol)
	if err != nil {
		return err
	}
	n := len(cats)
	if len(vals) < n {
		n = len(vals)
	}

	bar := charts.NewBar()
	bar.SetGlobalOptions(globalOpts(opt)...)

	items := make([]opts.BarData, n)
	for i := 0; i < n; i++ {
		items[i] = opts.BarData{Value: vals[i]}
	}
	bar.SetXAxis(cats[:n]).AddSeries(valueCol, items)

	page := components.NewPage()
	page.AddCharts(bar)
	return page.Render(w)
}

// BoxPlotHTML renders an interactive box plot as an HTML page.
func BoxPlotHTML(df *dataframe.DataFrame, categoryCol, valueCol string, w io.Writer, opt ChartOption) error {
	cats, err := colStrings(df, categoryCol)
	if err != nil {
		return err
	}
	vals, err := colFloats(df, valueCol)
	if err != nil {
		return err
	}

	_, order := uniqueIndex(cats)
	groups := map[string][]float64{}
	n := len(cats)
	if len(vals) < n {
		n = len(vals)
	}
	for i := 0; i < n; i++ {
		groups[cats[i]] = append(groups[cats[i]], vals[i])
	}

	bp := charts.NewBoxPlot()
	bp.SetGlobalOptions(globalOpts(opt)...)

	items := make([]opts.BoxPlotData, len(order))
	for i, cat := range order {
		items[i] = opts.BoxPlotData{Value: boxStats(groups[cat])}
	}
	bp.SetXAxis(order).AddSeries(valueCol, items)

	page := components.NewPage()
	page.AddCharts(bp)
	return page.Render(w)
}

func boxStats(vals []float64) [5]float64 {
	if len(vals) == 0 {
		return [5]float64{}
	}
	sorted := make([]float64, len(vals))
	copy(sorted, vals)
	sortFloat64s(sorted)
	n := len(sorted)
	return [5]float64{
		sorted[0],
		percentile(sorted, 25),
		percentile(sorted, 50),
		percentile(sorted, 75),
		sorted[n-1],
	}
}

func sortFloat64s(s []float64) {
	for i := 1; i < len(s); i++ {
		key := s[i]
		j := i - 1
		for j >= 0 && s[j] > key {
			s[j+1] = s[j]
			j--
		}
		s[j+1] = key
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := p / 100.0 * float64(len(sorted)-1)
	lo := int(idx)
	hi := lo + 1
	if hi >= len(sorted) {
		return sorted[len(sorted)-1]
	}
	frac := idx - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

// HeatmapHTML renders an interactive heatmap as an HTML page.
func HeatmapHTML(df *dataframe.DataFrame, xCol, yCol, valueCol string, w io.Writer, opt ChartOption) error {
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
	n := len(xs)
	if len(ys) < n {
		n = len(ys)
	}
	if len(vals) < n {
		n = len(vals)
	}

	xIdx, xOrder := uniqueIndex(xs[:n])
	yIdx, yOrder := uniqueIndex(ys[:n])

	sum := make([][]float64, len(xOrder))
	cnt := make([][]int, len(xOrder))
	for i := range xOrder {
		sum[i] = make([]float64, len(yOrder))
		cnt[i] = make([]int, len(yOrder))
	}
	for k := 0; k < n; k++ {
		xi := xIdx[xs[k]]
		yi := yIdx[ys[k]]
		sum[xi][yi] += vals[k]
		cnt[xi][yi]++
	}

	items := make([]opts.HeatMapData, 0, n)
	for xi := range xOrder {
		for yi := range yOrder {
			if cnt[xi][yi] > 0 {
				avg := sum[xi][yi] / float64(cnt[xi][yi])
				items = append(items, opts.HeatMapData{Value: [3]interface{}{xi, yi, avg}})
			}
		}
	}

	hm := charts.NewHeatMap()
	hm.SetGlobalOptions(globalOpts(opt)...)
	hm.SetXAxis(xOrder).AddSeries(valueCol, items)

	page := components.NewPage()
	page.AddCharts(hm)
	return page.Render(w)
}
