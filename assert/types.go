package assert

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type StatusAssertion struct {
	Expected int
}

func (a StatusAssertion) Evaluate(r *Response) Result {
	if r.StatusCode == a.Expected {
		return Result{Name: "status", Passed: true}
	}
	return Result{
		Name:    "status",
		Passed:  false,
		Message: fmt.Sprintf("expected %d, got %d", a.Expected, r.StatusCode),
	}
}

type HeaderAssertion struct {
	Key      string
	Expected string
}

func (a HeaderAssertion) Evaluate(r *Response) Result {
	name := fmt.Sprintf("header[%s]", a.Key)
	vals, ok := r.Headers[canonicalHeader(a.Key)]
	if !ok || len(vals) == 0 {
		return Result{Name: name, Passed: false, Message: "header not present"}
	}
	if vals[0] == a.Expected {
		return Result{Name: name, Passed: true}
	}
	return Result{
		Name:    name,
		Passed:  false,
		Message: fmt.Sprintf("expected %q, got %q", a.Expected, vals[0]),
	}
}

func canonicalHeader(s string) string {
	parts := strings.Split(strings.ToLower(s), "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "-")
}

type BodyContainsAssertion struct {
	Substring string
}

func (a BodyContainsAssertion) Evaluate(r *Response) Result {
	name := fmt.Sprintf("body_contains(%q)", a.Substring)
	if strings.Contains(string(r.Body), a.Substring) {
		return Result{Name: name, Passed: true}
	}
	return Result{Name: name, Passed: false, Message: "substring not found in body"}
}

type BodyMatchesAssertion struct {
	Pattern string
	re      *regexp.Regexp
}

func NewBodyMatchesAssertion(pattern string) (BodyMatchesAssertion, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return BodyMatchesAssertion{}, fmt.Errorf("invalid regex %q: %w", pattern, err)
	}
	return BodyMatchesAssertion{Pattern: pattern, re: re}, nil
}

func (a BodyMatchesAssertion) Evaluate(r *Response) Result {
	name := fmt.Sprintf("body_matches(%q)", a.Pattern)
	if a.re.Match(r.Body) {
		return Result{Name: name, Passed: true}
	}
	return Result{Name: name, Passed: false, Message: "pattern not matched in body"}
}

type JSONPathAssertion struct {
	Path     string
	Expected any
}

func (a JSONPathAssertion) Evaluate(r *Response) Result {
	name := fmt.Sprintf("json_path(%s)", a.Path)

	var root any
	if err := json.Unmarshal(r.Body, &root); err != nil {
		return Result{Name: name, Passed: false, Message: fmt.Sprintf("body is not valid JSON: %v", err)}
	}

	actual, err := resolvePath(root, strings.Split(a.Path, "."))
	if err != nil {
		return Result{Name: name, Passed: false, Message: err.Error()}
	}

	if jsonEqual(actual, a.Expected) {
		return Result{Name: name, Passed: true}
	}
	return Result{
		Name:    name,
		Passed:  false,
		Message: fmt.Sprintf("expected %v (%T), got %v (%T)", a.Expected, a.Expected, actual, actual),
	}
}

func resolvePath(node any, parts []string) (any, error) {
	if len(parts) == 0 {
		return node, nil
	}
	key := parts[0]
	switch v := node.(type) {
	case map[string]any:
		child, ok := v[key]
		if !ok {
			return nil, fmt.Errorf("key %q not found", key)
		}
		return resolvePath(child, parts[1:])
	case []any:
		idx, err := strconv.Atoi(key)
		if err != nil || idx < 0 || idx >= len(v) {
			return nil, fmt.Errorf("index %q out of range (len=%d)", key, len(v))
		}
		return resolvePath(v[idx], parts[1:])
	default:
		return nil, fmt.Errorf("cannot traverse into %T with key %q", node, key)
	}
}

func jsonEqual(actual, expected any) bool {
	switch e := expected.(type) {
	case int:
		if f, ok := actual.(float64); ok {
			return f == float64(e)
		}
	case float64:
		if f, ok := actual.(float64); ok {
			return f == e
		}
	case string:
		if s, ok := actual.(string); ok {
			return s == e
		}
	case bool:
		if b, ok := actual.(bool); ok {
			return b == e
		}
	}
	return fmt.Sprintf("%v", actual) == fmt.Sprintf("%v", expected)
}

type LatencyAssertion struct {
	MaxMs int
}

func (a LatencyAssertion) Evaluate(r *Response) Result {
	name := fmt.Sprintf("max_response_ms(%d)", a.MaxMs)
	if r.Duration <= time.Duration(a.MaxMs)*time.Millisecond {
		return Result{Name: name, Passed: true}
	}
	return Result{
		Name:    name,
		Passed:  false,
		Message: fmt.Sprintf("response took %dms, limit %dms", r.Duration.Milliseconds(), a.MaxMs),
	}
}
