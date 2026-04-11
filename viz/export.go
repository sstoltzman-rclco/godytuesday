package viz

import (
	"fmt"
	"io"
	"os"

	"github.com/go-gota/gota/dataframe"
)

// SaveSVG renders a static chart to an SVG file at path.
//
// chartFn is a function that writes a chart to an io.Writer and returns an
// error; typically a closure over Scatter, Line, Histogram, Bar, BoxPlot, or
// Heatmap with their arguments already bound.
func SaveSVG(path string, chartFn func(w io.Writer, format Format) error) error {
	return saveFile(path, func(w io.Writer) error {
		return chartFn(w, SVG)
	})
}

// SavePNG renders a static chart to a PNG file at path.
func SavePNG(path string, chartFn func(w io.Writer, format Format) error) error {
	return saveFile(path, func(w io.Writer) error {
		return chartFn(w, PNG)
	})
}

// SaveHTML renders an interactive chart to an HTML file at path.
//
// htmlFn is a function that writes an HTML chart to an io.Writer; typically
// a closure over ScatterHTML, LineHTML, HistogramHTML, BarHTML, BoxPlotHTML,
// or HeatmapHTML with their arguments already bound.
func SaveHTML(path string, htmlFn func(w io.Writer) error) error {
	return saveFile(path, htmlFn)
}

func saveFile(path string, fn func(w io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("save chart: create %q: %w", path, err)
	}
	defer f.Close()
	if err := fn(f); err != nil {
		return fmt.Errorf("save chart: render to %q: %w", path, err)
	}
	return nil
}

// SaveScatterSVG is a convenience wrapper that saves a scatter plot as SVG.
func SaveScatterSVG(path string, df *dataframe.DataFrame, xCol, yCol string, opt ChartOption) error {
	return SaveSVG(path, func(w io.Writer, format Format) error {
		return Scatter(df, xCol, yCol, w, format, opt)
	})
}

// SaveScatterPNG is a convenience wrapper that saves a scatter plot as PNG.
func SaveScatterPNG(path string, df *dataframe.DataFrame, xCol, yCol string, opt ChartOption) error {
	return SavePNG(path, func(w io.Writer, format Format) error {
		return Scatter(df, xCol, yCol, w, format, opt)
	})
}

// SaveScatterHTML is a convenience wrapper that saves a scatter plot as HTML.
func SaveScatterHTML(path string, df *dataframe.DataFrame, xCol, yCol string, opt ChartOption) error {
	return SaveHTML(path, func(w io.Writer) error {
		return ScatterHTML(df, xCol, yCol, w, opt)
	})
}

// SaveLineSVG is a convenience wrapper that saves a line chart as SVG.
func SaveLineSVG(path string, df *dataframe.DataFrame, xCol, yCol string, opt ChartOption) error {
	return SaveSVG(path, func(w io.Writer, format Format) error {
		return Line(df, xCol, yCol, w, format, opt)
	})
}

// SaveLineHTML is a convenience wrapper that saves a line chart as HTML.
func SaveLineHTML(path string, df *dataframe.DataFrame, xCol, yCol string, opt ChartOption) error {
	return SaveHTML(path, func(w io.Writer) error {
		return LineHTML(df, xCol, yCol, w, opt)
	})
}

// SaveHistogramSVG is a convenience wrapper that saves a histogram as SVG.
func SaveHistogramSVG(path string, df *dataframe.DataFrame, col string, bins int, opt ChartOption) error {
	return SaveSVG(path, func(w io.Writer, format Format) error {
		return Histogram(df, col, bins, w, format, opt)
	})
}

// SaveHistogramHTML is a convenience wrapper that saves a histogram as HTML.
func SaveHistogramHTML(path string, df *dataframe.DataFrame, col string, bins int, opt ChartOption) error {
	return SaveHTML(path, func(w io.Writer) error {
		return HistogramHTML(df, col, bins, w, opt)
	})
}

// SaveBarSVG is a convenience wrapper that saves a bar chart as SVG.
func SaveBarSVG(path string, df *dataframe.DataFrame, catCol, valCol string, opt ChartOption) error {
	return SaveSVG(path, func(w io.Writer, format Format) error {
		return Bar(df, catCol, valCol, w, format, opt)
	})
}

// SaveBarHTML is a convenience wrapper that saves a bar chart as HTML.
func SaveBarHTML(path string, df *dataframe.DataFrame, catCol, valCol string, opt ChartOption) error {
	return SaveHTML(path, func(w io.Writer) error {
		return BarHTML(df, catCol, valCol, w, opt)
	})
}

// SaveBoxPlotSVG is a convenience wrapper that saves a box plot as SVG.
func SaveBoxPlotSVG(path string, df *dataframe.DataFrame, catCol, valCol string, opt ChartOption) error {
	return SaveSVG(path, func(w io.Writer, format Format) error {
		return BoxPlot(df, catCol, valCol, w, format, opt)
	})
}

// SaveBoxPlotHTML is a convenience wrapper that saves a box plot as HTML.
func SaveBoxPlotHTML(path string, df *dataframe.DataFrame, catCol, valCol string, opt ChartOption) error {
	return SaveHTML(path, func(w io.Writer) error {
		return BoxPlotHTML(df, catCol, valCol, w, opt)
	})
}

// SaveHeatmapSVG is a convenience wrapper that saves a heatmap as SVG.
func SaveHeatmapSVG(path string, df *dataframe.DataFrame, xCol, yCol, valCol string, opt ChartOption) error {
	return SaveSVG(path, func(w io.Writer, format Format) error {
		return Heatmap(df, xCol, yCol, valCol, w, format, opt)
	})
}

// SaveHeatmapHTML is a convenience wrapper that saves a heatmap as HTML.
func SaveHeatmapHTML(path string, df *dataframe.DataFrame, xCol, yCol, valCol string, opt ChartOption) error {
	return SaveHTML(path, func(w io.Writer) error {
		return HeatmapHTML(df, xCol, yCol, valCol, w, opt)
	})
}
