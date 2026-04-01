package assert

import "time"

type Response struct {
	StatusCode int
	Headers    map[string][]string
	Body       []byte
	Duration   time.Duration
}

type Result struct {
	Name    string
	Passed  bool
	Message string
}

type Assertion interface {
	Evaluate(r *Response) Result
}
