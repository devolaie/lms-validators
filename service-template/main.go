// Minimal validator
package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/devolaie/lms-validators/validator"
)

// testCase is one input/output pair defined by the instructor
// inner structure is specific to each module
type testCase struct {
	Input  json.RawMessage `json:"input"`
	Output json.RawMessage `json:"output"`
}

type result struct {
	TotalTests  int `json:"totalTests"`
	PassedTests int `json:"passedTests"`
	FailedTests int `json:"failedTests"`
}

func main() {
	validator.Serve(run)
}

// run receives "<submission>|<testCasesJSON>"
// returns result as text (stored on server)
func run(input string) (string, error) {
	submission, testCasesJSON, found := strings.Cut(input, "|")
	if !found {
		return "", fmt.Errorf("invalid input: expected '<submission>|<testCases>'")
	}

	var testCases []testCase
	if err := json.Unmarshal([]byte(testCasesJSON), &testCases); err != nil {
		return "", fmt.Errorf("parsing test cases: %w", err)
	}

	passed := 0
	for _, tc := range testCases {
		if check(submission, tc) {
			passed++
		}
	}

	out, err := json.Marshal(result{
		TotalTests:  len(testCases),
		PassedTests: passed,
		FailedTests: len(testCases) - passed,
	})
	if err != nil {
		return "", fmt.Errorf("encoding result: %w", err)
	}
	return string(out), nil
}

// runs submission against a single test case
// template accepts any non-empty submission
func check(submission string, tc testCase) bool {
	return strings.TrimSpace(submission) != ""
}
