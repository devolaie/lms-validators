package sim

import (
	"strings"
	"testing"
)

func TestExecute(t *testing.T) {
	tests := []struct {
		name         string
		config       *TMConfig
		input        string
		expectOutput string // blanks trimmed
		expectHalted bool
		expectError  string
	}{
		{
			name:         "appends one",
			config:       appendOneMachine(),
			input:        "11",
			expectOutput: "111",
			expectHalted: true,
		},
		{
			name:         "empty input",
			config:       appendOneMachine(),
			input:        "",
			expectOutput: "1",
			expectHalted: true,
		},
		{
			name:         "error state",
			config:       singleStateMachine(Cell{Type: CellErr}),
			input:        "1",
			expectHalted: true,
			expectError:  "error state",
		},
		{
			name:        "runs off the tape",
			config:      singleStateMachine(Cell{Type: CellWork, State: 0, Write: "1", Dir: "L"}),
			input:       "1",
			expectError: "out of bounds",
		},
		{
			name:   "never halts",
			config: singleStateMachine(Cell{Type: CellWork, State: 0, Write: "1", Dir: "-"}),
			input:  "1",
		},
		{
			name:        "invalid input symbol",
			config:      appendOneMachine(),
			input:       "12",
			expectError: "invalid input symbol '2'",
		},
		{
			name:        "input longer than the tape allows",
			config:      appendOneMachine(),
			input:       strings.Repeat("1", TapeSize),
			expectError: "does not fit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewTuringMachine(tt.config).Execute(tt.input, 1000)

			if got.Halted != tt.expectHalted {
				t.Errorf("Halted = %v, expected %v", got.Halted, tt.expectHalted)
			}

			if tt.expectError == "" {
				if got.Error {
					t.Fatalf("unexpected error: %s", got.Message)
				}
			} else if !got.Error || !strings.Contains(got.Message, tt.expectError) {
				t.Fatalf("got error=%v message=%q, expected error containing %q", got.Error, got.Message, tt.expectError)
			}

			if tt.expectHalted && tt.expectError == "" {
				if out := strings.Trim(got.Tape, Blank); out != tt.expectOutput {
					t.Errorf("output = %q, expected %q", out, tt.expectOutput)
				}
			}
		})
	}
}

//	v
//
// 11111
func TestExecute_StartFromRightPlacesInputToTheLeft(t *testing.T) {
	tm := NewTuringMachine(singleStateMachine(Cell{Type: CellHalt}))
	tm.config.StartFromLeft = false

	got := tm.Execute("111", 10)

	if got.Error {
		t.Fatalf("unexpected error: %s", got.Message)
	}

	if tm.head != StartPos {
		t.Errorf("head = %d, expected %d", tm.head, StartPos)
	}

	expectTape := strings.Repeat(Blank, StartPos-2) + "111" + strings.Repeat(Blank, TapeSize-StartPos-1)
	if got.Tape != expectTape {
		t.Errorf("input placed at the wrong position:\n got %q\nexpected %q", got.Tape, expectTape)
	}
}
