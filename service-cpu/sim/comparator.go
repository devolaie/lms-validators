package sim

import (
	"fmt"
)

type ComparisonResult struct {
	AllMatch    bool
	PassedTests int
	FailedTests int
	Score       int
	Details     string
}

func CompareStates(actual, expected *CPUState) *ComparisonResult {
	result := &ComparisonResult{
		AllMatch: true,
		Details:  "",
	}

	if actual.Registers == nil {
		actual.Registers = make(map[string]int)
	}
	if actual.Accumulator == nil {
		actual.Accumulator = make(map[string]int)
	}
	if actual.Flags == nil {
		actual.Flags = make(map[string]int)
	}
	if actual.Memory == nil {
		actual.Memory = make(map[int]int)
	}

	if expected.Registers == nil {
		expected.Registers = make(map[string]int)
	}
	if expected.Accumulator == nil {
		expected.Accumulator = make(map[string]int)
	}
	if expected.Flags == nil {
		expected.Flags = make(map[string]int)
	}
	if expected.Memory == nil {
		expected.Memory = make(map[int]int)
	}

	var failures []string
	totalTests := 0

	for regName, expectedVal := range expected.Registers {
		totalTests++
		actualVal := actual.Registers[regName]
		if actualVal != expectedVal {
			result.AllMatch = false
			result.FailedTests++
			failures = append(failures, fmt.Sprintf(
				"Register %s: expected 0x%02X (%d), got 0x%02X (%d)",
				regName, expectedVal, expectedVal, actualVal, actualVal,
			))
		} else {
			result.PassedTests++
		}
	}

	for accName, expectedVal := range expected.Accumulator {
		totalTests++
		actualVal := actual.Accumulator[accName]
		if actualVal != expectedVal {
			result.AllMatch = false
			result.FailedTests++
			failures = append(failures, fmt.Sprintf(
				"Accumulator %s: expected 0x%02X (%d), got 0x%02X (%d)",
				accName, expectedVal, expectedVal, actualVal, actualVal,
			))
		} else {
			result.PassedTests++
		}
	}

	for flagName, expectedVal := range expected.Flags {
		totalTests++
		actualVal := actual.Flags[flagName]
		if actualVal != expectedVal {
			result.AllMatch = false
			result.FailedTests++
			failures = append(failures, fmt.Sprintf(
				"Flag %s: expected %d, got %d",
				flagName, expectedVal, actualVal,
			))
		} else {
			result.PassedTests++
		}
	}

	for addr, expectedVal := range expected.Memory {
		if expectedVal == 0 {
			continue
		}
		totalTests++
		actualVal := actual.Memory[addr]
		if actualVal != expectedVal {
			result.AllMatch = false
			result.FailedTests++
			failures = append(failures, fmt.Sprintf(
				"Memory[0x%04X]: expected 0x%02X (%d), got 0x%02X (%d)",
				addr, expectedVal, expectedVal, actualVal, actualVal,
			))
		} else {
			result.PassedTests++
		}
	}

	if totalTests > 0 {
		result.Score = (result.PassedTests * 100) / totalTests
	} else {
		result.Score = 100
	}

	if len(failures) > 0 {
		result.Details = "Contact instructor for detailed information."
	} else {
		result.Details = "All checks passed successfully!"
	}

	return result
}
