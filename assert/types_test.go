package assert_test

import (
	"testing"
	"time"

	"github.com/rohansunder/go-api-test-runner/assert"
)

func resp(status int, body string, headers map[string][]string, duration time.Duration) *assert.Response {
	if headers == nil {
		headers = map[string][]string{}
	}
	return &assert.Response{
		StatusCode: status,
		Body:       []byte(body),
		Headers:    headers,
		Duration:   duration,
	}
}

func TestStatusAssertion(t *testing.T) {
	t.Run("passes when status matches", func(t *testing.T) {
		r := assert.StatusAssertion{Expected: 200}.Evaluate(resp(200, "", nil, 0))
		if !r.Passed {
			t.Fatalf("expected pass, got: %s", r.Message)
		}
	})
	t.Run("fails when status differs", func(t *testing.T) {
		r := assert.StatusAssertion{Expected: 200}.Evaluate(resp(404, "", nil, 0))
		if r.Passed {
			t.Fatal("expected fail")
		}
	})
}

func TestBodyContainsAssertion(t *testing.T) {
	t.Run("passes when substring present", func(t *testing.T) {
		r := assert.BodyContainsAssertion{Substring: "hello"}.Evaluate(resp(200, "say hello world", nil, 0))
		if !r.Passed {
			t.Fatalf("expected pass, got: %s", r.Message)
		}
	})
	t.Run("fails when substring absent", func(t *testing.T) {
		r := assert.BodyContainsAssertion{Substring: "missing"}.Evaluate(resp(200, "some body", nil, 0))
		if r.Passed {
			t.Fatal("expected fail")
		}
	})
}

func TestJSONPathAssertion(t *testing.T) {
	body := `{"user":{"id":42,"name":"alice"},"items":[{"sku":"A1"},{"sku":"B2"}]}`

	cases := []struct {
		path     string
		expected any
		wantPass bool
	}{
		{"user.id", 42, true},
		{"user.name", "alice", true},
		{"user.id", 99, false},
		{"items.0.sku", "A1", true},
		{"items.1.sku", "B2", true},
		{"items.1.sku", "X9", false},
		{"missing.key", "x", false},
	}

	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			r := assert.JSONPathAssertion{Path: c.path, Expected: c.expected}.Evaluate(resp(200, body, nil, 0))
			if r.Passed != c.wantPass {
				t.Fatalf("path=%s expected pass=%v, message: %s", c.path, c.wantPass, r.Message)
			}
		})
	}
}

func TestLatencyAssertion(t *testing.T) {
	t.Run("passes when within limit", func(t *testing.T) {
		r := assert.LatencyAssertion{MaxMs: 500}.Evaluate(resp(200, "", nil, 100*time.Millisecond))
		if !r.Passed {
			t.Fatalf("expected pass, got: %s", r.Message)
		}
	})
	t.Run("fails when over limit", func(t *testing.T) {
		r := assert.LatencyAssertion{MaxMs: 100}.Evaluate(resp(200, "", nil, 200*time.Millisecond))
		if r.Passed {
			t.Fatal("expected fail")
		}
	})
}

func TestHeaderAssertion(t *testing.T) {
	headers := map[string][]string{
		"Content-Type": {"application/json"},
	}
	t.Run("passes on matching header", func(t *testing.T) {
		r := assert.HeaderAssertion{Key: "content-type", Expected: "application/json"}.Evaluate(resp(200, "", headers, 0))
		if !r.Passed {
			t.Fatalf("expected pass, got: %s", r.Message)
		}
	})
	t.Run("fails on absent header", func(t *testing.T) {
		r := assert.HeaderAssertion{Key: "x-missing", Expected: "value"}.Evaluate(resp(200, "", headers, 0))
		if r.Passed {
			t.Fatal("expected fail")
		}
	})
}
