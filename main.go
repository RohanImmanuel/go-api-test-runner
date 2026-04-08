package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/rohansunder/go-api-test-runner/config"
	"github.com/rohansunder/go-api-test-runner/httpclient"
	"github.com/rohansunder/go-api-test-runner/report"
	"github.com/rohansunder/go-api-test-runner/runner"
)

func main() {
	file := flag.String("file", "testdata/example.yaml", "path to the YAML test suite file")
	parallel := flag.Int("parallel", 1, "number of tests to run concurrently")
	verbose := flag.Bool("verbose", false, "print passing assertions alongside failures")
	flag.Parse()

	suite, err := config.Load(*file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	client := httpclient.New()
	r := runner.New(client, *parallel)
	results := r.Run(context.Background(), suite)

	passed, total := report.Print(os.Stdout, suite.Name, results, *verbose)
	if passed < total {
		os.Exit(1)
	}
}
