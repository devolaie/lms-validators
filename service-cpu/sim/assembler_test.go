package sim

import (
	"maps"
	"strings"
	"testing"
)

func TestAssemble(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		expected map[int]int
	}{
		{
			name:     "single instruction",
			source:   "HLT",
			expected: map[int]int{0: 0x76},
		},
		{
			name:     "immediate value takes a second byte",
			source:   "MVI A,5\nHLT",
			expected: map[int]int{0: 0x3E, 1: 5, 2: 0x76},
		},
		{
			name:     "hex value",
			source:   "MVI B, 0xFF",
			expected: map[int]int{0: 0x06, 1: 0xFF},
		},
		{
			name:     "spaces around operands",
			source:   "MOV A, B\nMOV  C ,A",
			expected: map[int]int{0: 0x78, 1: 0x4F},
		},
		{
			name:     "case, tabs, comments, blank lines",
			source:   "; header comment\n\n\tadd b   ; A = A + B\nhlt",
			expected: map[int]int{0: 0x80, 1: 0x76},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			was, err := Assemble(tt.source)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !maps.Equal(was.Bytes, tt.expected) {
				t.Errorf("bytes = %v, expected %v", was.Bytes, tt.expected)
			}
			if was.Size != len(tt.expected) {
				t.Errorf("size = %d, expected %d", was.Size, len(tt.expected))
			}
		})
	}
}

func TestAssemble_Errors(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		expectedErr string
	}{
		{
			name:        "trailing characters after a register",
			source:      "ADD BX",
			expectedErr: "unknown instruction 'ADD BX'",
		},
		{
			name:        "trailing characters after a mnemonic",
			source:      "HLTX",
			expectedErr: "unknown instruction 'HLTX'",
		},
		{
			name:        "missing comma",
			source:      "MOV A B",
			expectedErr: "unknown instruction",
		},
		{
			name:        "unsupported register pair",
			source:      "MOV B,C",
			expectedErr: "unknown instruction",
		},
		{
			name:        "missing immediate value",
			source:      "MVI A",
			expectedErr: "MVI A expects a value",
		},
		{
			name:        "value that is not a number",
			source:      "MVI A, five",
			expectedErr: "invalid number 'FIVE'",
		},
		{
			name:        "value too large for a byte",
			source:      "MVI A, 256",
			expectedErr: "does not fit in a byte",
		},
		{
			name:        "error reports the line number",
			source:      "MVI A,1\nHLT\nNOPE",
			expectedErr: "line 3:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Assemble(tt.source)
			if err == nil || !strings.Contains(err.Error(), tt.expectedErr) {
				t.Fatalf("err = %v, expected error containing %q", err, tt.expectedErr)
			}
		})
	}
}
