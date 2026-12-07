package sim

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestCompare(t *testing.T) {
	actual := newState(CPUState{
		Memory:      Memory{0x10: 5, 0x20: 9},
		Registers:   map[string]int{"B": 1, "C": 2},
		Accumulator: map[string]int{"A": 3},
		Flags:       map[string]int{"Z": 1},
	})

	tests := []struct {
		name               string
		expected           CPUState
		expectedChecked    int
		expectedMismatches []string
	}{
		{
			name:            "empty | no checks",
			expected:        CPUState{},
			expectedChecked: 0,
		},
		{
			name: "only listed values are checked",
			expected: CPUState{
				Registers: map[string]int{"B": 1},
				Memory:    Memory{0x10: 5},
			},
			expectedChecked: 2,
		},
		{
			name:            "explicit zero must be zero",
			expected:        CPUState{Memory: Memory{0x20: 0}},
			expectedChecked: 1,
			expectedMismatches: []string{
				"Memory[0x0020]: expected 0x00 (0), was 0x09 (9)",
			},
		},
		{
			name: "mismatches are reported in order",
			expected: CPUState{
				Registers:   map[string]int{"C": 7, "B": 6},
				Accumulator: map[string]int{"A": 3},
				Flags:       map[string]int{"Z": 0},
			},
			expectedChecked: 4,
			expectedMismatches: []string{
				"Register B: expected 0x06 (6), was 0x01 (1)",
				"Register C: expected 0x07 (7), was 0x02 (2)",
				"Flag Z: expected 0, was 1",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			was := Compare(actual, tt.expected)
			if was.Checked != tt.expectedChecked {
				t.Errorf("checked = %d, expected %d", was.Checked, tt.expectedChecked)
			}
			if !slices.Equal(was.Mismatches, tt.expectedMismatches) {
				t.Errorf("mismatches:\n was %q\nexpected %q", was.Mismatches, tt.expectedMismatches)
			}
		})
	}
}

func TestComparison_Score(t *testing.T) {
	c := Comparison{Checked: 4, Mismatches: []string{"x"}}
	if was := c.Score(); was != 75 {
		t.Errorf("score = %d, expected 75", was)
	}
	if was := (Comparison{}).Score(); was != 100 {
		t.Errorf("score with nothing checked = %d, expected 100", was)
	}
}

func TestMemory_UnmarshalJSON(t *testing.T) {
	var state CPUState
	err := json.Unmarshal([]byte(`{"memory": {"16": 1, "0x44": 22, "0XFF": 3}}`), &state)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := Memory{16: 1, 0x44: 22, 0xFF: 3}
	if len(state.Memory) != len(expected) {
		t.Fatalf("memory = %v, expected %v", state.Memory, expected)
	}
	for addr, v := range expected {
		if state.Memory[addr] != v {
			t.Errorf("memory[0x%X] = %d, expected %d", addr, state.Memory[addr], v)
		}
	}

	if err := json.Unmarshal([]byte(`{"memory": {"abc": 1}}`), &state); err == nil {
		t.Error("expected an error for an invalid address")
	}
}
