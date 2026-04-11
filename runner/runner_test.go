package runner_test

import (
	"context"
	"testing"
	"time"

	"github.com/rohansunder/go-api-test-runner/assert"
	"github.com/rohansunder/go-api-test-runner/config"
	"github.com/rohansunder/go-api-test-runner/runner"
)

type stubExecutor struct {
	response *assert.Response
	err      error
}

func (s *stubExecutor) Do(_ context.Context, _ config.Test) (*assert.Response, error) {
	return s.response, s.err
}

func suite(tests ...config.Test) *config.Suite {
	return &config.Suite{Name: "test suite", Tests: tests}
}

func TestRunner_AllPass(t *testing.T) {
	exec := &stubExecutor{
		response: &assert.Response{
			StatusCode: 200,
			Body:       []byte(`{"id":1}`),
			Headers:    map[string][]string{},
			Duration:   50 * time.Millisecond,
		},
	}
	r := runner.New(exec, 1)
	results := r.Run(context.Background(), suite(config.Test{
		Name:   "get user",
		Method: "GET",
		URL:    "http://example.com/user/1",
		Assertions: config.Assertions{
			Status: 200,
			JSONPath: []config.JSONPathAssertion{
				{Path: "id", Expected: 1},
			},
		},
	}))

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if !results[0].Passed {
		t.Fatalf("expected pass, got failures: %+v", results[0].Assertions)
	}
}

func TestRunner_AssertionFail(t *testing.T) {
	exec := &stubExecutor{
		response: &assert.Response{
			StatusCode: 404,
			Body:       []byte(`{}`),
			Headers:    map[string][]string{},
			Duration:   20 * time.Millisecond,
		},
	}
	r := runner.New(exec, 1)
	results := r.Run(context.Background(), suite(config.Test{
		Name:       "expects 200 but gets 404",
		Method:     "GET",
		URL:        "http://example.com/missing",
		Assertions: config.Assertions{Status: 200},
	}))

	if results[0].Passed {
		t.Fatal("expected fail")
	}
}

func TestRunner_RequestError(t *testing.T) {
	exec := &stubExecutor{err: context.DeadlineExceeded}
	r := runner.New(exec, 1)
	results := r.Run(context.Background(), suite(config.Test{
		Name:   "timeout test",
		Method: "GET",
		URL:    "http://example.com",
	}))

	if results[0].Passed {
		t.Fatal("expected fail on request error")
	}
	if results[0].Err == nil {
		t.Fatal("expected Err to be set")
	}
}

func TestRunner_Parallel(t *testing.T) {
	exec := &stubExecutor{
		response: &assert.Response{
			StatusCode: 200,
			Body:       []byte(`{}`),
			Headers:    map[string][]string{},
			Duration:   10 * time.Millisecond,
		},
	}
	tests := make([]config.Test, 10)
	for i := range tests {
		tests[i] = config.Test{
			Name:       "parallel test",
			Method:     "GET",
			URL:        "http://example.com",
			Assertions: config.Assertions{Status: 200},
		}
	}
	r := runner.New(exec, 5)
	results := r.Run(context.Background(), suite(tests...))
	for i, res := range results {
		if !res.Passed {
			t.Fatalf("test %d failed unexpectedly", i)
		}
	}
}
