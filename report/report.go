// Package report provides auto-EDA and HTML report generation for DataFrames.
package report

import (
	"context"
	"fmt"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"

	"github.com/sstoltzman-rclco/godytuesday/analysis"
	"github.com/sstoltzman-rclco/godytuesday/clean"
)

// SectionType identifies the kind of content in a Section.
type SectionType int

const (
	SectionOverview      SectionType = iota // dataset shape and column types
	SectionSummaryStats                     // descriptive statistics table
	SectionDistributions                    // per-column value counts
	SectionCorrelations                     // correlation matrix
	SectionMissingValues                    // missing-value report
	SectionTable                            // arbitrary DataFrame table
)

// ColumnInfo describes a single column in an overview section.
type ColumnInfo struct {
	Name string
	Type string
}

// OverviewPayload is the Content type for SectionOverview.
type OverviewPayload struct {
	Rows    int
	Cols    int
	Columns []ColumnInfo
}

// SummaryPayload is the Content type for SectionSummaryStats.
type SummaryPayload struct {
	Stats []analysis.SummaryStats
	Err   error
}

// DistEntry holds value-count data for one column.
type DistEntry struct {
	Column string
	Table  *dataframe.DataFrame
}

// CorrelationPayload is the Content type for SectionCorrelations.
type CorrelationPayload struct {
	Matrix *analysis.CorrelationMatrix
	Err    error
}

// Section is one logical block inside a Report.
type Section struct {
	Title   string
	Type    SectionType
	Content interface{} // typed payload; see each SectionType for the concrete type
}

// Report is the top-level structure produced by ReportBuilder or AutoEDA.
type Report struct {
	Title    string
	Sections []Section
}

// ReportOption configures a ReportBuilder.
type ReportOption func(*ReportBuilder)

// WithMaxTableRows limits how many rows are shown in table sections.
func WithMaxTableRows(n int) ReportOption {
	return func(rb *ReportBuilder) { rb.maxTableRows = n }
}

// ReportBuilder assembles a Report with a fluent API.
type ReportBuilder struct {
	title        string
	sections     []Section
	maxTableRows int
}

// NewReportBuilder creates a new builder with the given report title.
func NewReportBuilder(title string, opts ...ReportOption) *ReportBuilder {
	rb := &ReportBuilder{title: title, maxTableRows: 50}
	for _, o := range opts {
		o(rb)
	}
	return rb
}

// AddOverview adds a section describing the dataset shape and column types.
func (rb *ReportBuilder) AddOverview(df *dataframe.DataFrame) *ReportBuilder {
	rb.addOverviewSection(df)
	return rb
}

// AddSummaryStats adds descriptive statistics for numeric columns.
func (rb *ReportBuilder) AddSummaryStats(df *dataframe.DataFrame) *ReportBuilder {
	rb.addSummarySection(df)
	return rb
}

// AddDistributions adds per-column value counts for all string/int columns.
func (rb *ReportBuilder) AddDistributions(df *dataframe.DataFrame) *ReportBuilder {
	rb.addDistributionsSection(df)
	return rb
}

// AddCorrelations adds a Pearson correlation matrix section.
func (rb *ReportBuilder) AddCorrelations(df *dataframe.DataFrame) *ReportBuilder {
	rb.addCorrelationsSection(df)
	return rb
}

// AddMissingValues adds a missing-value statistics section.
func (rb *ReportBuilder) AddMissingValues(df *dataframe.DataFrame) *ReportBuilder {
	rb.addMissingSection(df)
	return rb
}

// AddTable adds an arbitrary DataFrame as a table section.
func (rb *ReportBuilder) AddTable(title string, df *dataframe.DataFrame) *ReportBuilder {
	rb.sections = append(rb.sections, Section{
		Title:   title,
		Type:    SectionTable,
		Content: df,
	})
	return rb
}

// Build finalises and returns the Report.
// ctx is accepted for future cancellation support.
func (rb *ReportBuilder) Build(_ context.Context) (*Report, error) {
	if rb.title == "" {
		return nil, fmt.Errorf("report title must not be empty")
	}
	return &Report{
		Title:    rb.title,
		Sections: rb.sections,
	}, nil
}

// ─── internal section builders (shared by fluent API and AutoEDA) ─────────────

func (rb *ReportBuilder) addOverviewSection(df *dataframe.DataFrame) {
	infos := make([]ColumnInfo, len(df.Names()))
	for i, name := range df.Names() {
		infos[i] = ColumnInfo{Name: name, Type: fmt.Sprintf("%v", df.Col(name).Type())}
	}
	rb.sections = append(rb.sections, Section{
		Title: "Overview",
		Type:  SectionOverview,
		Content: OverviewPayload{
			Rows:    df.Nrow(),
			Cols:    df.Ncol(),
			Columns: infos,
		},
	})
}

func (rb *ReportBuilder) addSummarySection(df *dataframe.DataFrame) {
	stats, err := analysis.Summary(df)
	rb.sections = append(rb.sections, Section{
		Title:   "Summary Statistics",
		Type:    SectionSummaryStats,
		Content: SummaryPayload{Stats: stats, Err: err},
	})
}

func (rb *ReportBuilder) addDistributionsSection(df *dataframe.DataFrame) {
	var entries []DistEntry
	for _, name := range df.Names() {
		col := df.Col(name)
		if col.Type() == series.String || col.Type() == series.Int {
			vc, err := analysis.ValueCounts(df, name)
			if err == nil {
				entries = append(entries, DistEntry{Column: name, Table: vc})
			}
		}
	}
	rb.sections = append(rb.sections, Section{
		Title:   "Distributions",
		Type:    SectionDistributions,
		Content: entries,
	})
}

func (rb *ReportBuilder) addCorrelationsSection(df *dataframe.DataFrame) {
	cm, err := analysis.Correlation(df, analysis.Pearson)
	rb.sections = append(rb.sections, Section{
		Title:   "Correlations (Pearson)",
		Type:    SectionCorrelations,
		Content: CorrelationPayload{Matrix: cm, Err: err},
	})
}

func (rb *ReportBuilder) addMissingSection(df *dataframe.DataFrame) {
	mr := clean.MissingReport(df)
	rb.sections = append(rb.sections, Section{
		Title:   "Missing Values",
		Type:    SectionMissingValues,
		Content: mr,
	})
}
