package report

import (
	"context"
	"fmt"

	"github.com/go-gota/gota/dataframe"
)

// AutoEDA generates a complete Exploratory Data Analysis report for df.
//
// The returned *Report contains the following sections, in order:
//  1. Overview       – dataset shape and per-column types
//  2. Summary Stats  – descriptive statistics for numeric columns
//  3. Distributions  – value counts for categorical / integer columns
//  4. Correlations   – Pearson correlation matrix for numeric columns
//  5. Missing Values – per-column missing-value counts and percentages
//
// opts are the same ReportOption values accepted by NewReportBuilder.
func AutoEDA(ctx context.Context, df *dataframe.DataFrame, title string, opts ...ReportOption) (*Report, error) {
	if df == nil {
		return nil, fmt.Errorf("autoeda: df must not be nil")
	}
	if title == "" {
		title = "Exploratory Data Analysis"
	}

	rb := NewReportBuilder(title, opts...)

	rb.addOverviewSection(df)
	rb.addSummarySection(df)
	rb.addDistributionsSection(df)
	rb.addCorrelationsSection(df)
	rb.addMissingSection(df)

	return rb.Build(ctx)
}
