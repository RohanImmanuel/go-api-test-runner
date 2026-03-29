package config

import (
	"fmt"
	"os"
	"regexp"

	"gopkg.in/yaml.v3"
)

type Suite struct {
	Name  string `yaml:"name"`
	Tests []Test `yaml:"tests"`
}

type Test struct {
	Name       string            `yaml:"name"`
	Method     string            `yaml:"method"`
	URL        string            `yaml:"url"`
	Headers    map[string]string `yaml:"headers"`
	Body       string            `yaml:"body"`
	TimeoutMs  int               `yaml:"timeout_ms"`
	Assertions Assertions        `yaml:"assert"`
}

type Assertions struct {
	Status        int                  `yaml:"status"`
	Headers       map[string]string    `yaml:"headers"`
	BodyContains  []string             `yaml:"body_contains"`
	BodyMatches   []string             `yaml:"body_matches"`
	JSONPath      []JSONPathAssertion  `yaml:"json_path"`
	MaxResponseMs int                  `yaml:"max_response_ms"`
}

type JSONPathAssertion struct {
	Path     string `yaml:"path"`
	Expected any    `yaml:"expected"`
}

var envVarPattern = regexp.MustCompile(`\$\{([^}]+)\}`)

func Load(path string) (*Suite, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	expanded := envVarPattern.ReplaceAllStringFunc(string(raw), func(match string) string {
		key := envVarPattern.FindStringSubmatch(match)[1]
		if val := os.Getenv(key); val != "" {
			return val
		}
		return match
	})

	var suite Suite
	if err := yaml.Unmarshal([]byte(expanded), &suite); err != nil {
		return nil, fmt.Errorf("parsing yaml: %w", err)
	}

	return &suite, nil
}
