package sim

import (
	"encoding/json"
	"fmt"
	"strings"
)

type CPUState struct {
	Memory      map[int]int    `json:"memory"`
	Registers   map[string]int `json:"registers"`
	Accumulator map[string]int `json:"accumulator"`
	Flags       map[string]int `json:"flags"`
}

type TestCase struct {
	Input  CPUState
	Output CPUState
}

type ValidationRequest struct {
	SubmittedData string
	TestCases     []TestCase
}

type ValidationResult struct {
	Success     bool
	Score       int
	Message     string
	Details     string
	TestsPassed int
	TestsFailed int
	TestResults []TestResult
}

type TestResult struct {
	TestNumber int
	Passed     bool
	Score      int
	Message    string
	Details    string
}

func Run(input string) (string, error) {
	// submittedData|[{"input":{...},"output":{...}},...]
	parts := strings.SplitN(input, "|", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid input format, expected: submittedData|testCasesJSON")
	}

	var testCasesData []struct {
		Input  json.RawMessage `json:"input"`
		Output json.RawMessage `json:"output"`
	}

	if err := json.Unmarshal([]byte(parts[1]), &testCasesData); err != nil {
		return "", fmt.Errorf("failed to parse test cases JSON: %w", err)
	}

	var testCases []TestCase
	for _, tc := range testCasesData {
		var input, output CPUState

		if err := json.Unmarshal(tc.Input, &input); err != nil {
			return "", fmt.Errorf("failed to parse input state: %w", err)
		}

		if err := json.Unmarshal(tc.Output, &output); err != nil {
			return "", fmt.Errorf("failed to parse output state: %w", err)
		}

		ensureStateInitialized(&input)
		ensureStateInitialized(&output)

		testCases = append(testCases, TestCase{
			Input:  input,
			Output: output,
		})
	}

	req := ValidationRequest{
		SubmittedData: parts[0],
		TestCases:     testCases,
	}

	result, err := ValidateSubmission(req)
	if err != nil {
		return "", fmt.Errorf("validation error: %w", err)
	}

	output := fmt.Sprintf("Validation Result:\n")
	output += fmt.Sprintf("===================\n")
	output += fmt.Sprintf("Overall Score: %d/100\n", result.Score)
	output += fmt.Sprintf("Tests Passed: %d/%d\n", result.TestsPassed, result.TestsPassed+result.TestsFailed)
	output += fmt.Sprintf("Status: %v\n\n", result.Message)

	for _, tr := range result.TestResults {
		output += fmt.Sprintf("Test %d: %s\n", tr.TestNumber, tr.Message)
		if !tr.Passed && tr.Details != "" {
			output += fmt.Sprintf("  %s\n", strings.ReplaceAll(tr.Details, "\n", "\n  "))
		}
		output += "\n"
	}

	if result.Details != "" {
		output += fmt.Sprintf("Summary:\n%s\n", result.Details)
	}

	return output, nil
}

func ensureStateInitialized(state *CPUState) {
	if state.Memory == nil {
		state.Memory = make(map[int]int)
	}
	if state.Registers == nil {
		state.Registers = map[string]int{
			"B": 0, "C": 0, "D": 0, "E": 0,
			"H": 0, "L": 0, "SP": 0, "PC": 0,
		}
	}
	if state.Accumulator == nil {
		state.Accumulator = map[string]int{
			"A": 0, "ALatch": 0, "Temp": 0,
		}
	}
	if state.Flags == nil {
		state.Flags = map[string]int{
			"Z": 0, "S": 0, "P": 0, "CY": 0, "AC": 0,
		}
	}
}

func ValidateSubmission(req ValidationRequest) (*ValidationResult, error) {
	compiledMemory, err := CompileCode(req.SubmittedData)
	if err != nil {
		return &ValidationResult{
			Success: false,
			Score:   0,
			Message: "Compilation Failed",
			Details: err.Error(),
		}, nil
	}

	var testResults []TestResult
	totalScore := 0

	for i, testCase := range req.TestCases {
		testNum := i + 1

		memory := make(map[int]int)
		for k, v := range compiledMemory {
			memory[k] = v
		}

		for addr, val := range testCase.Input.Memory {
			memory[addr] = val
		}

		state := &CPUState{
			Memory:      memory,
			Registers:   copyMap(testCase.Input.Registers),
			Accumulator: copyMap(testCase.Input.Accumulator),
			Flags:       copyMap(testCase.Input.Flags),
		}

		execErr := ExecuteProgram(state, 1000)

		if execErr != nil {
			testResults = append(testResults, TestResult{
				TestNumber: testNum,
				Passed:     false,
				Score:      0,
				Message:    "FAILED - Execution Error",
				Details:    execErr.Error(),
			})
			continue
		}

		comparison := CompareStates(state, &testCase.Output)

		testResult := TestResult{
			TestNumber: testNum,
			Passed:     comparison.AllMatch,
			Score:      comparison.Score,
			Details:    comparison.Details,
		}

		if comparison.AllMatch {
			testResult.Message = fmt.Sprintf("PASSED (%d/100)", comparison.Score)
		} else {
			testResult.Message = fmt.Sprintf("FAILED (%d/100)", comparison.Score)
		}

		testResults = append(testResults, testResult)
		totalScore += comparison.Score
	}

	avgScore := 0
	passed := 0
	failed := 0

	if len(testResults) > 0 {
		avgScore = totalScore / len(testResults)
		for _, tr := range testResults {
			if tr.Passed {
				passed++
			} else {
				failed++
			}
		}
	}

	result := &ValidationResult{
		Success:     failed == 0,
		Score:       avgScore,
		TestsPassed: passed,
		TestsFailed: failed,
		TestResults: testResults,
	}

	if result.Success {
		result.Message = "All tests passed! Excellent work!"
	} else {
		result.Message = fmt.Sprintf("%d/%d tests passed", passed, len(testResults))
	}

	if failed > 0 {
		result.Details = fmt.Sprintf("Review the failed test cases above to understand what went wrong.")
	} else {
		result.Details = "Your solution correctly handles all test cases!"
	}

	return result, nil
}

func copyMap(original map[string]int) map[string]int {
	copy := make(map[string]int)
	for k, v := range original {
		copy[k] = v
	}
	return copy
}
