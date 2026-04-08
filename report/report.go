package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/fatih/color"

	"github.com/rohansunder/go-api-test-runner/runner"
)

var (
	pass    = color.New(color.FgGreen, color.Bold)
	fail    = color.New(color.FgRed, color.Bold)
	dim     = color.New(color.Faint)
	heading = color.New(color.FgCyan, color.Bold)
)

func Print(w io.Writer, suiteName string, results []runner.TestResult, verbose bool) (passed, total int) {
	total = len(results)
	fmt.Fprintf(w, "\n%s\n", heading.Sprintf("Suite: %s", suiteName))
	fmt.Fprintln(w, strings.Repeat("─", 60))

	for _, r := range results {
		printTestResult(w, r, verbose)
		if r.Passed {
			passed++
		}
	}

	fmt.Fprintln(w, strings.Repeat("─", 60))
	printSummary(w, passed, total)
	return passed, total
}

func printTestResult(w io.Writer, r runner.TestResult, verbose bool) {
	if r.Err != nil {
		fmt.Fprintf(w, "  %s  %s\n", fail.Sprint("FAIL"), r.TestName)
		fmt.Fprintf(w, "       %s\n", dim.Sprintf("error: %v", r.Err))
		return
	}

	status := pass.Sprint("PASS")
	if !r.Passed {
		status = fail.Sprint("FAIL")
	}
	fmt.Fprintf(w, "  %s  %s\n", status, r.TestName)

	for _, a := range r.Assertions {
		if !a.Passed {
			fmt.Fprintf(w, "       %s  %s — %s\n", fail.Sprint("✗"), dim.Sprint(a.Name), a.Message)
		} else if verbose {
			fmt.Fprintf(w, "       %s  %s\n", pass.Sprint("✓"), dim.Sprint(a.Name))
		}
	}
}

func printSummary(w io.Writer, passed, total int) {
	failed := total - passed
	if failed == 0 {
		fmt.Fprintf(w, "\n%s  %d/%d tests passed\n\n", pass.Sprint("PASS"), passed, total)
	} else {
		fmt.Fprintf(w, "\n%s  %d/%d tests passed, %d failed\n\n", fail.Sprint("FAIL"), passed, total, failed)
	}
}
