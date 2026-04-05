package runner

import (
	"context"
	"fmt"
	"sync"

	"github.com/rohansunder/go-api-test-runner/assert"
	"github.com/rohansunder/go-api-test-runner/config"
)

type Executor interface {
	Do(ctx context.Context, t config.Test) (*assert.Response, error)
}

type TestResult struct {
	TestName   string
	Passed     bool
	Assertions []assert.Result
	Err        error
}

type Runner struct {
	executor Executor
	parallel int
}

func New(executor Executor, parallel int) *Runner {
	if parallel < 1 {
		parallel = 1
	}
	return &Runner{executor: executor, parallel: parallel}
}

func (r *Runner) Run(ctx context.Context, suite *config.Suite) []TestResult {
	results := make([]TestResult, len(suite.Tests))

	type job struct {
		idx  int
		test config.Test
	}

	jobs := make(chan job, len(suite.Tests))
	for i, t := range suite.Tests {
		jobs <- job{i, t}
	}
	close(jobs)

	var wg sync.WaitGroup
	for range r.parallel {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				results[j.idx] = r.runOne(ctx, j.test)
			}
		}()
	}

	wg.Wait()
	return results
}

func (r *Runner) runOne(ctx context.Context, t config.Test) TestResult {
	assertions, err := buildAssertions(t.Assertions)
	if err != nil {
		return TestResult{TestName: t.Name, Passed: false, Err: err}
	}

	resp, err := r.executor.Do(ctx, t)
	if err != nil {
		return TestResult{TestName: t.Name, Passed: false, Err: err}
	}

	var results []assert.Result
	allPassed := true
	for _, a := range assertions {
		res := a.Evaluate(resp)
		results = append(results, res)
		if !res.Passed {
			allPassed = false
		}
	}

	return TestResult{
		TestName:   t.Name,
		Passed:     allPassed,
		Assertions: results,
	}
}

func buildAssertions(cfg config.Assertions) ([]assert.Assertion, error) {
	var assertions []assert.Assertion

	if cfg.Status != 0 {
		assertions = append(assertions, assert.StatusAssertion{Expected: cfg.Status})
	}
	for k, v := range cfg.Headers {
		assertions = append(assertions, assert.HeaderAssertion{Key: k, Expected: v})
	}
	for _, s := range cfg.BodyContains {
		assertions = append(assertions, assert.BodyContainsAssertion{Substring: s})
	}
	for _, pattern := range cfg.BodyMatches {
		a, err := assert.NewBodyMatchesAssertion(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid assertion: %w", err)
		}
		assertions = append(assertions, a)
	}
	for _, jp := range cfg.JSONPath {
		assertions = append(assertions, assert.JSONPathAssertion{Path: jp.Path, Expected: jp.Expected})
	}
	if cfg.MaxResponseMs > 0 {
		assertions = append(assertions, assert.LatencyAssertion{MaxMs: cfg.MaxResponseMs})
	}

	return assertions, nil
}
