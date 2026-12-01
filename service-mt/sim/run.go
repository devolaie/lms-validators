package sim

import (
	"encoding/json"
	"fmt"
	"strings"
)

func Run(input string) (string, error) {
	parts := strings.SplitN(input, "|", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid input format: expected 'config|testCases'")
	}

	configJSON := parts[0]
	testCasesJSON := parts[1]

	var config TMConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return "", fmt.Errorf("failed to parse TM configuration: %w", err)
	}

	var testCases []TestCase
	if err := json.Unmarshal([]byte(testCasesJSON), &testCases); err != nil {
		return "", fmt.Errorf("failed to parse test cases: %w", err)
	}

	if err := config.Validate(); err != nil {
		return "", fmt.Errorf("invalid TM configuration: %w", err)
	}

	results := make([]TestResult, 0, len(testCases))
	passedCount := 0

	for i, testCase := range testCases {
		result := runTestCase(&config, testCase, i+1)
		results = append(results, result)
		if result.Passed {
			passedCount++
		}
	}

	response := ValidationResponse{
		TotalTests:  len(testCases),
		PassedTests: passedCount,
		FailedTests: len(testCases) - passedCount,
		Results:     results,
	}

	responseJSON, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}

	return string(responseJSON), nil
}

func runTestCase(config *TMConfig, testCase TestCase, testNum int) TestResult {
	result := TestResult{
		TestNumber: testNum,
		Input:      testCase.Input,
		Expected:   testCase.Output,
	}

	tm := NewTuringMachine(config)

	const maxSteps = 100000
	finalTape, halted, isError, steps, errorMsg := tm.Execute(testCase.Input, maxSteps)

	result.Steps = steps
	result.Halted = halted
	result.Error = isError

	if isError {
		result.Passed = false
		result.Message = fmt.Sprintf("Error: %s", errorMsg)
		result.ActualOutput = ""
		return result
	}

	if !halted {
		result.Passed = false
		result.Message = fmt.Sprintf("Machine did not halt within %d steps", maxSteps)
		result.ActualOutput = finalTape
		return result
	}

	actualOutput := strings.Trim(finalTape, "#")
	result.ActualOutput = actualOutput

	expectedOutput := strings.Trim(testCase.Output, "#")
	if actualOutput == expectedOutput {
		result.Passed = true
		result.Message = fmt.Sprintf("Correct! Completed in %d steps", steps)
	} else {
		result.Passed = false
		result.Message = fmt.Sprintf("Output mismatch. Expected: '%s', Got: '%s'", expectedOutput, actualOutput)
	}

	return result
}
