package sim

import (
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	source := "MOV A,B\nADD C\nHLT"
	testCases := `[
		{"input": {"registers": {"B": 2, "C": 3}}, "output": {"accumulator": {"A": 5}}},
		{"input": {"registers": {"B": 1, "C": 1}}, "output": {"accumulator": {"A": 3}, "flags": {"Z": 0}}}
	]`

	out, err := Run(source + "|" + testCases)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	for _, expected := range []string{
		"Overall Score: 75/100",
		"Tests Passed: 1/2",
		"Test 1: PASSED (100/100)",
		"Test 2: FAILED (50/100)",
		"Accumulator A: expected 0x03 (3), was 0x02 (2)",
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("report is missing %q:\n%s", expected, out)
		}
	}
}

func TestRun_CompileError(t *testing.T) {
	out, err := Run(`ADD BX|[{"input": {}, "output": {}}]`)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !strings.Contains(out, "Compilation Failed") || !strings.Contains(out, "unknown instruction 'ADD BX'") {
		t.Errorf("unexpected report:\n%s", out)
	}
}

func TestRun_RejectsBadInput(t *testing.T) {
	for name, input := range map[string]string{
		"no separator":    "HLT",
		"invalid JSON":    "HLT|not json",
		"invalid address": `HLT|[{"input": {"memory": {"zz": 1}}, "output": {}}]`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Run(input); err == nil {
				t.Error("expected an error, was nil")
			}
		})
	}
}

// program should be loaded over input (instructor-defined) memory
func TestValidate_ProgramLoadedOverInputMemory(t *testing.T) {
	tc := TestCase{
		Input:  CPUState{Memory: Memory{0x00: 0xFF, 0x50: 0x11}},
		Output: CPUState{Memory: Memory{0x00: 0x76, 0x50: 0x11}},
	}

	report := Validate("HLT", []TestCase{tc})

	if len(report.Tests) != 1 || !report.Tests[0].Passed {
		t.Fatalf("expected the test to pass, was %+v", report.Tests)
	}
}
