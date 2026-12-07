package sim

import (
	"encoding/json"
	"fmt"
	"strings"
)

// guard against infinite loops
const MaxSteps = 100000

// entry point
// input:: <TMConfig JSON>|<[]TestCase JSON>
// result is a ValidationResponse
func Run(input string) (string, error) {
	configJSON, testCasesJSON, found := strings.Cut(input, "|")
	if !found {
		return "", fmt.Errorf("invalid input format: expected 'config|testCases'")
	}

	var config TMConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return "", fmt.Errorf("failed to parse TM configuration: %w", err)
	}
	if err := config.Validate(); err != nil {
		return "", fmt.Errorf("invalid TM configuration: %w", err)
	}

	var testCases []TestCase
	if err := json.Unmarshal([]byte(testCasesJSON), &testCases); err != nil {
		return "", fmt.Errorf("failed to parse test cases: %w", err)
	}

	response := ValidationResponse{
		TotalTests: len(testCases),
		Results:    make([]TestResult, 0, len(testCases)),
	}

	for i, testCase := range testCases {
		result := runTestCase(&config, testCase, i+1)
		if result.Passed {
			response.PassedTests++
		}
		response.Results = append(response.Results, result)
	}
	response.FailedTests = response.TotalTests - response.PassedTests

	responseJSON, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}

	return string(responseJSON), nil
}

func runTestCase(config *TMConfig, testCase TestCase, testNum int) TestResult {
	run := NewTuringMachine(config).Execute(testCase.Input, MaxSteps)

	result := TestResult{
		TestNumber: testNum,
		Input:      testCase.Input,
		Expected:   testCase.Output,
		Steps:      run.Steps,
		Halted:     run.Halted,
		Error:      run.Error,
	}

	switch {
	case run.Error:
		result.Message = "Error: " + run.Message
	case !run.Halted:
		result.Message = fmt.Sprintf("Machine did not halt within %d steps", MaxSteps)
		result.ActualOutput = strings.Trim(run.Tape, Blank)
	default:
		result.ActualOutput = strings.Trim(run.Tape, Blank)
		expected := strings.Trim(testCase.Output, Blank)
		result.Passed = result.ActualOutput == expected
		if result.Passed {
			result.Message = fmt.Sprintf("Correct! Completed in %d steps", run.Steps)
		} else {
			result.Message = fmt.Sprintf("Output mismatch. Expected: '%s', Got: '%s'", expected, result.ActualOutput)
		}
	}

	return result
}
