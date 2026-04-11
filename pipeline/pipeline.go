// Package pipeline provides a fluent data pipeline engine for chaining
// DataFrame transformations with timing and error reporting.
package pipeline

import (
	"context"
	"fmt"
	"time"

	"github.com/go-gota/gota/dataframe"
)

// Step is a single transformation in a pipeline.
type Step interface {
	// Execute applies the step's transformation to df and returns the result.
	Execute(ctx context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error)
	// Name returns a human-readable name for this step.
	Name() string
}

// StepFunc adapts a plain function to the Step interface.
type StepFunc struct {
	name string
	fn   func(context.Context, *dataframe.DataFrame) (*dataframe.DataFrame, error)
}

// Execute calls the underlying function.
func (s StepFunc) Execute(ctx context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
	return s.fn(ctx, df)
}

// Name returns the step name.
func (s StepFunc) Name() string { return s.name }

// NewStepFunc creates a StepFunc with the given name and function.
func NewStepFunc(name string, fn func(context.Context, *dataframe.DataFrame) (*dataframe.DataFrame, error)) StepFunc {
	return StepFunc{name: name, fn: fn}
}

// PipelineResult holds the outcome of a pipeline run.
type PipelineResult struct {
	// Final is the DataFrame produced by the last step.
	Final *dataframe.DataFrame
	// StepTimings maps each step name to its execution duration.
	StepTimings map[string]time.Duration
	// Duration is the total wall-clock time for the full pipeline run.
	Duration time.Duration
}

// Pipeline is an ordered sequence of Steps that transforms a DataFrame.
type Pipeline struct {
	name  string
	steps []Step
}

// New creates a new empty Pipeline with the given name.
func New(name string) *Pipeline {
	return &Pipeline{name: name}
}

// Name returns the pipeline name.
func (p *Pipeline) Name() string { return p.name }

// Then appends a Step to the pipeline and returns the pipeline for chaining.
func (p *Pipeline) Then(step Step) *Pipeline {
	p.steps = append(p.steps, step)
	return p
}

// ThenFunc appends a plain function as a named step and returns the pipeline for chaining.
func (p *Pipeline) ThenFunc(name string, fn func(context.Context, *dataframe.DataFrame) (*dataframe.DataFrame, error)) *Pipeline {
	return p.Then(NewStepFunc(name, fn))
}

// Run executes all steps in order, starting with df.
// It records timing for each step and the total duration.
// If any step returns an error the run stops immediately and the error is returned.
func (p *Pipeline) Run(ctx context.Context, df *dataframe.DataFrame) (*PipelineResult, error) {
	result := &PipelineResult{
		StepTimings: make(map[string]time.Duration, len(p.steps)),
	}

	start := time.Now()
	current := df

	for _, step := range p.steps {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("pipeline %q cancelled before step %q: %w", p.name, step.Name(), err)
		}

		stepStart := time.Now()
		next, err := step.Execute(ctx, current)
		elapsed := time.Since(stepStart)

		result.StepTimings[step.Name()] = elapsed

		if err != nil {
			return nil, fmt.Errorf("pipeline %q step %q: %w", p.name, step.Name(), err)
		}
		if next == nil {
			return nil, fmt.Errorf("pipeline %q step %q returned nil DataFrame", p.name, step.Name())
		}
		current = next
	}

	result.Duration = time.Since(start)
	result.Final = current
	return result, nil
}
