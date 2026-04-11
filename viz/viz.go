// Package viz provides chart rendering for TidyTuesday datasets.
//
// It supports two backends:
//   - Static (SVG/PNG) via gonum/plot
//   - Interactive (HTML) via go-echarts
package viz

import (
	"io"
)

// Format specifies the output format for a chart.
type Format int

const (
	// SVG produces a static scalable vector graphic.
	SVG Format = iota
	// PNG produces a static raster image.
	PNG
	// HTML produces an interactive HTML page via go-echarts.
	HTML
)

// String returns the canonical file extension for a Format.
func (f Format) String() string {
	switch f {
	case SVG:
		return "svg"
	case PNG:
		return "png"
	case HTML:
		return "html"
	default:
		return "svg"
	}
}

// Chart is the common interface for all chart types.
type Chart interface {
	// Render writes the chart to w in the chart's native format.
	Render(w io.Writer) error
	// Title returns the chart title.
	Title() string
	// Size returns the chart width and height in pixels.
	Size() (width, height int)
	// Theme returns the Theme applied to this chart.
	Theme() Theme
}

// Theme controls the visual appearance of a chart.
type Theme struct {
	Name            string
	Background      string   // hex color, e.g. "#ffffff"
	Foreground      string   // hex color for text / axes
	GridColor       string
	Colors          []string // ordered palette
}

// Default is a clean light-background theme.
var Default = Theme{
	Name:       "default",
	Background: "#ffffff",
	Foreground: "#333333",
	GridColor:  "#e0e0e0",
	Colors:     Tableau10,
}

// Dark is a dark-background theme suitable for dashboards.
var Dark = Theme{
	Name:       "dark",
	Background: "#1e1e2e",
	Foreground: "#cdd6f4",
	GridColor:  "#313244",
	Colors:     Pastel,
}

// Minimal is a stripped-down theme with no grid lines.
var Minimal = Theme{
	Name:       "minimal",
	Background: "#fafafa",
	Foreground: "#222222",
	GridColor:  "#fafafa", // same as background → invisible
	Colors:     Muted,
}

// ChartOption configures a chart.
type ChartOption struct {
	Title  string
	Width  int    // pixels; 0 → 800
	Height int    // pixels; 0 → 500
	Theme  Theme
	XLabel string
	YLabel string
}

func (o *ChartOption) width() int {
	if o.Width == 0 {
		return 800
	}
	return o.Width
}

func (o *ChartOption) height() int {
	if o.Height == 0 {
		return 500
	}
	return o.Height
}

func (o *ChartOption) theme() Theme {
	if o.Theme.Name == "" {
		return Default
	}
	return o.Theme
}
