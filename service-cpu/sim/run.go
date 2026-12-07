package sim

import (
	"encoding/json"
	"fmt"
	"strings"
)

// starting state and expected final state provided by instructor
type TestCase struct {
	Input  CPUState `json:"input"`
	Output CPUState `json:"output"`
}

// submition validation result
type Report struct {
	CompileError string
	Tests        []TestResult
}

type TestResult struct {
	Passed     bool
	Score      int
	Error      string
	Mismatches []string
}

// validator entry point - <source code>|<test cases JSON>
func Run(input string) (string, error) {
	source, testCasesJSON, found := strings.Cut(input, "|")

	if !found {
		return "", fmt.Errorf("invalid input format, expected: submittedData|testCasesJSON")
	}

	var testCases []TestCase
	if err := json.Unmarshal([]byte(testCasesJSON), &testCases); err != nil {
		return "", fmt.Errorf("failed to parse test cases JSON: %w", err)
	}

	return Validate(source, testCases).String(), nil
}

// builds program and runs it
func Validate(source string, testCases []TestCase) Report {
	program, err := Assemble(source)
	if err != nil {
		return Report{CompileError: err.Error()}
	}

	report := Report{Tests: make([]TestResult, 0, len(testCases))}
	for _, testCase := range testCases {
		report.Tests = append(report.Tests, runTest(program, testCase))
	}

	return report
}

func runTest(program Program, testCase TestCase) TestResult {
	state := newState(testCase.Input)

	for addr, b := range program.Bytes {
		state.Memory[addr] = b
	}

	if err := Execute(state, MaxSteps); err != nil {
		return TestResult{Error: err.Error()}
	}

	c := Compare(state, testCase.Output)

	return TestResult{
		Passed:     len(c.Mismatches) == 0,
		Score:      c.Score(),
		Mismatches: c.Mismatches,
	}
}

func (r Report) Score() int {
	if len(r.Tests) == 0 {
		return 0
	}

	total := 0
	for _, t := range r.Tests {
		total += t.Score
	}
	return total / len(r.Tests)
}

func (r Report) passed() int {
	n := 0
	for _, t := range r.Tests {
		if t.Passed {
			n++
		}
	}

	return n
}

// output for student
func (r Report) String() string {
	var b strings.Builder
	b.WriteString("Validation Result:\n===================\n")

	if r.CompileError != "" {
		b.WriteString("Overall Score: 0/100\nStatus: Compilation Failed\n")
		fmt.Fprintf(&b, "	%s\n", r.CompileError)
		return b.String()
	}

	passed := r.passed()
	fmt.Fprintf(&b, "Overall Score: %d/100\n", r.Score())
	fmt.Fprintf(&b, "Tests Passed: %d/%d\n", passed, len(r.Tests))

	if passed == len(r.Tests) {
		b.WriteString("Status: All tests passed!\n")
	} else {
		fmt.Fprintf(&b, "Status: %d/%d tests passed\n", passed, len(r.Tests))
	}

	for i, t := range r.Tests {
		switch {
		case t.Error != "":
			fmt.Fprintf(&b, "\nTest %d: FAILED - Execution Error\n  %s\n", i+1, t.Error)
		case t.Passed:
			fmt.Fprintf(&b, "\nTest %d: PASSED (%d/100)\n", i+1, t.Score)
		default:
			fmt.Fprintf(&b, "\nTest %d: FAILED (%d/100)\n", i+1, t.Score)
			for _, m := range t.Mismatches {
				fmt.Fprintf(&b, "  %s\n", m)
			}
		}
	}

	return b.String()
}
