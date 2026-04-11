package pipeline

import (
	"context"
	"fmt"
	"math/rand"
	"sort"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"

	"github.com/sstoltzman-rclco/godytuesday/clean"
)

// DropNAStep returns a Step that removes rows with missing values.
// If cols is empty all columns are checked; otherwise only the named cols.
func DropNAStep(cols ...string) Step {
	name := "DropNA"
	if len(cols) > 0 {
		name = fmt.Sprintf("DropNA(%v)", cols)
	}
	return NewStepFunc(name, func(_ context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
		var opts []clean.CleanOption
		if len(cols) > 0 {
			opts = append(opts, clean.WithColumns(cols...))
		}
		result := clean.DropNA(df, opts...)
		return result, nil
	})
}

// FillNAStep returns a Step that fills missing values using the given strategy.
// If cols is empty all numeric columns are filled.
func FillNAStep(strategy clean.FillStrategy, cols ...string) Step {
	name := fmt.Sprintf("FillNA(strategy=%d)", strategy)
	return NewStepFunc(name, func(_ context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
		var opts []clean.CleanOption
		if len(cols) > 0 {
			opts = append(opts, clean.WithColumns(cols...))
		}
		result, err := clean.FillNA(df, strategy, opts...)
		if err != nil {
			return nil, err
		}
		return result, nil
	})
}

// NormalizeStep returns a Step that scales numeric columns using the given method.
// If cols is empty all numeric columns are scaled.
func NormalizeStep(method clean.NormalizeMethod, cols ...string) Step {
	name := fmt.Sprintf("Normalize(method=%d)", method)
	return NewStepFunc(name, func(_ context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
		var opts []clean.CleanOption
		if len(cols) > 0 {
			opts = append(opts, clean.WithColumns(cols...))
		}
		result, _, err := clean.Normalize(df, method, opts...)
		if err != nil {
			return nil, err
		}
		return result, nil
	})
}

// SelectColumnsStep returns a Step that keeps only the named columns.
func SelectColumnsStep(cols ...string) Step {
	return NewStepFunc(fmt.Sprintf("SelectColumns(%v)", cols), func(_ context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
		if len(cols) == 0 {
			return df, nil
		}
		result := df.Select(cols)
		if result.Err != nil {
			return nil, fmt.Errorf("SelectColumns: %w", result.Err)
		}
		return &result, nil
	})
}

// FilterStep returns a Step that keeps only rows where the value in col
// satisfies predicate. The predicate receives the raw value (interface{}) for
// each row and should return true to keep the row.
func FilterStep(col string, predicate func(val interface{}) bool) Step {
	return NewStepFunc(fmt.Sprintf("Filter(%s)", col), func(_ context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
		s := df.Col(col)
		if s.Err != nil {
			return nil, fmt.Errorf("FilterStep: column %q: %w", col, s.Err)
		}

		keepRows := make([]int, 0, df.Nrow())
		for i := 0; i < df.Nrow(); i++ {
			if predicate(s.Val(i)) {
				keepRows = append(keepRows, i)
			}
		}

		result := df.Subset(keepRows)
		if result.Err != nil {
			return nil, fmt.Errorf("FilterStep: %w", result.Err)
		}
		return &result, nil
	})
}

// RenameStep returns a Step that renames columns according to mapping.
// The mapping key is the old column name; the value is the new name.
func RenameStep(mapping map[string]string) Step {
	return NewStepFunc("Rename", func(_ context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
		// Build the new column set by mutating each renamed series.
		result := *df
		for oldName, newName := range mapping {
			s := result.Col(oldName)
			if s.Err != nil {
				return nil, fmt.Errorf("RenameStep: column %q: %w", oldName, s.Err)
			}
			// Create a copy of the series with the new name.
			renamed := series.New(seriesVals(s), s.Type(), newName)
			// Add the renamed column, then drop the old one.
			result = result.Mutate(renamed)
			// Drop the old column only if it differs from the new name.
			if oldName != newName {
				result = result.Select(withoutCol(result.Names(), oldName))
				if result.Err != nil {
					return nil, fmt.Errorf("RenameStep: dropping old column %q: %w", oldName, result.Err)
				}
			}
		}
		return &result, nil
	})
}

// SortStep returns a Step that sorts the DataFrame by the given column.
// ascending=true sorts A→Z / low→high; ascending=false reverses the order.
func SortStep(col string, ascending bool) Step {
	return NewStepFunc(fmt.Sprintf("Sort(%s,asc=%v)", col, ascending), func(_ context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
		s := df.Col(col)
		if s.Err != nil {
			return nil, fmt.Errorf("SortStep: column %q: %w", col, s.Err)
		}

		// Build an index slice and sort it.
		indices := make([]int, df.Nrow())
		for i := range indices {
			indices[i] = i
		}

		sort.SliceStable(indices, func(a, b int) bool {
			va := s.Val(indices[a])
			vb := s.Val(indices[b])
			if ascending {
				return compareVals(va, vb)
			}
			return compareVals(vb, va)
		})

		result := df.Subset(indices)
		if result.Err != nil {
			return nil, fmt.Errorf("SortStep: %w", result.Err)
		}
		return &result, nil
	})
}

// SampleStep returns a Step that randomly samples n rows (without replacement).
// seed controls the random number generator; use 0 for a non-deterministic seed.
func SampleStep(n int, seed int64) Step {
	return NewStepFunc(fmt.Sprintf("Sample(n=%d)", n), func(_ context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
		nRows := df.Nrow()
		if n <= 0 {
			return df, nil
		}
		if n >= nRows {
			return df, nil
		}

		var rng *rand.Rand
		if seed == 0 {
			rng = rand.New(rand.NewSource(rand.Int63())) //nolint:gosec
		} else {
			rng = rand.New(rand.NewSource(seed))
		}

		// Fisher-Yates shuffle on a copy of the index slice.
		indices := make([]int, nRows)
		for i := range indices {
			indices[i] = i
		}
		for i := nRows - 1; i > 0; i-- {
			j := rng.Intn(i + 1)
			indices[i], indices[j] = indices[j], indices[i]
		}

		sampled := indices[:n]
		sort.Ints(sampled) // preserve original row order

		result := df.Subset(sampled)
		if result.Err != nil {
			return nil, fmt.Errorf("SampleStep: %w", result.Err)
		}
		return &result, nil
	})
}

// --- helpers ---

// seriesVals extracts all values from a Series as []interface{}.
func seriesVals(s series.Series) []interface{} {
	vals := make([]interface{}, s.Len())
	for i := 0; i < s.Len(); i++ {
		vals[i] = s.Val(i)
	}
	return vals
}

// withoutCol returns names with target removed.
func withoutCol(names []string, target string) []string {
	out := make([]string, 0, len(names)-1)
	for _, n := range names {
		if n != target {
			out = append(out, n)
		}
	}
	return out
}

// compareVals returns true if a < b for comparable types.
func compareVals(a, b interface{}) bool {
	switch av := a.(type) {
	case float64:
		if bv, ok := b.(float64); ok {
			return av < bv
		}
	case int:
		switch bv := b.(type) {
		case int:
			return av < bv
		case float64:
			return float64(av) < bv
		}
	case int64:
		if bv, ok := b.(int64); ok {
			return av < bv
		}
	case string:
		if bv, ok := b.(string); ok {
			return av < bv
		}
	}
	return false
}
