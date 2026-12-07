package sim

import (
	"strings"
	"testing"
)

func TestExecute_Instructions(t *testing.T) {
	tests := []struct {
		name          string
		source        string
		a, b, c       int // starting reg
		cy            int // starting carry
		expectedA     int
		expectedB     int
		expectedFlags map[string]int
	}{
		{
			name:      "MOV A,B",
			source:    "MOV A,B",
			b:         7,
			expectedA: 7,
			expectedB: 7,
		},
		{
			name:      "MOV B,A",
			source:    "MOV B,A",
			a:         9,
			expectedA: 9,
			expectedB: 9,
		},
		{
			name:      "MVI B",
			source:    "MVI B, 0x2A",
			expectedB: 0x2A,
		},
		{
			name:   "ADD (6C + 2E)",
			source: "ADD B", a: 0x6C, b: 0x2E,
			expectedA:     0x9A,
			expectedFlags: map[string]int{"Z": 0, "S": 1, "P": 1, "CY": 0, "AC": 1},
		},
		{
			name:   "ADD | carry | zero",
			source: "ADD C", a: 0x3A, c: 0xC6,
			expectedA:     0x00,
			expectedFlags: map[string]int{"Z": 1, "S": 0, "P": 1, "CY": 1, "AC": 1},
		},
		{
			name:   "SUB (3E - 3E)",
			source: "SUB B", a: 0x3E, b: 0x3E,
			expectedA:     0x00,
			expectedFlags: map[string]int{"Z": 1, "S": 0, "P": 1, "CY": 0, "AC": 1},
		},
		{
			name:   "SUB | borrow",
			source: "SUB C", a: 0x02, c: 0x05,
			expectedA:     0xFD,
			expectedFlags: map[string]int{"Z": 0, "S": 1, "P": 0, "CY": 1, "AC": 0},
		},
		{
			name:   "INR (99)",
			source: "INR A", a: 0x99,
			expectedA:     0x9A,
			expectedFlags: map[string]int{"Z": 0, "S": 1, "P": 1, "AC": 0},
		},
		{
			name:   "INR | wraps | no CY",
			source: "INR A", a: 0xFF, cy: 0,
			expectedA:     0x00,
			expectedFlags: map[string]int{"Z": 1, "S": 0, "P": 1, "CY": 0, "AC": 1},
		},
		{
			name:   "DCR (40)",
			source: "DCR A", a: 0x40,
			expectedA:     0x3F,
			expectedFlags: map[string]int{"Z": 0, "S": 0, "P": 1, "AC": 0},
		},
		{
			name:   "DCR | wraps | no CY",
			source: "DCR A", a: 0x00, cy: 1,
			expectedA:     0xFF,
			expectedFlags: map[string]int{"Z": 0, "S": 1, "P": 1, "CY": 1, "AC": 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program, err := Assemble(tt.source + "\nHLT")
			if err != nil {
				t.Fatalf("assemble: %v", err)
			}

			state := newState(CPUState{
				Memory:      program.Bytes,
				Registers:   map[string]int{"B": tt.b, "C": tt.c},
				Accumulator: map[string]int{"A": tt.a},
				Flags:       map[string]int{"CY": tt.cy},
			})
			if err := Execute(state, MaxSteps); err != nil {
				t.Fatalf("execute: %v", err)
			}

			if was := state.reg("A"); was != tt.expectedA {
				t.Errorf("A = 0x%02X, expected 0x%02X", was, tt.expectedA)
			}
			if tt.expectedB != 0 {
				if was := state.reg("B"); was != tt.expectedB {
					t.Errorf("B = 0x%02X, expected 0x%02X", was, tt.expectedB)
				}
			}
			for flag, expected := range tt.expectedFlags {
				if was := state.Flags[flag]; was != expected {
					t.Errorf("flag %s = %d, expected %d", flag, was, expected)
				}
			}
			if pc := state.Registers["PC"]; pc != program.Size-1 {
				t.Errorf("PC = %d, expected %d (on the HLT)", pc, program.Size-1)
			}
		})
	}
}

func TestExecute_Errors(t *testing.T) {
	tests := []struct {
		name        string
		memory      Memory
		expectedErr string
	}{
		{
			name:        "runs past the end of the program",
			memory:      Memory{0: 0x3C},
			expectedErr: "reached empty memory at PC=0x0001",
		},
		{
			name:        "unsupported opcode",
			memory:      Memory{0: 0xFF},
			expectedErr: "unknown opcode 0xFF at PC=0x0000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Execute(newState(CPUState{Memory: tt.memory}), MaxSteps)
			if err == nil || !strings.Contains(err.Error(), tt.expectedErr) {
				t.Fatalf("err = %v, expected error containing %q", err, tt.expectedErr)
			}
		})
	}
}

func TestExecute_StepLimit(t *testing.T) {
	memory := Memory{}
	for addr := 0; addr < 20; addr++ {
		memory[addr] = 0x3C // INR A | no HLT
	}

	err := Execute(newState(CPUState{Memory: memory}), 10)
	if err == nil || !strings.Contains(err.Error(), "no HLT within 10 steps") {
		t.Fatalf("err = %v, expected step limit error", err)
	}
}
