package sim

import (
	"fmt"
	"strings"
)

const (
	TapeSize = 99
	StartPos = TapeSize / 2
	Blank    = "#"
)

// runs one TMConfig
type TuringMachine struct {
	config *TMConfig
	tape   []string
	head   int
	state  int
}

// end run description
type ExecResult struct {
	Tape    string // tape with blanks
	Halted  bool   // reached HLT or ERR
	Error   bool   // reached ERR or couldn't continue
	Steps   int
	Message string // reason for ERR
}

func NewTuringMachine(config *TMConfig) *TuringMachine {
	return &TuringMachine{
		config: config,
		tape:   make([]string, TapeSize),
	}
}

// loads input and runs the machine until it halts, fails or reaches maxSteps
// Halted is false when it reaches maxSteps
func (tm *TuringMachine) Execute(input string, maxSteps int) ExecResult {
	if err := tm.load(input); err != nil {
		return ExecResult{Error: true, Message: err.Error()}
	}

	for steps := 0; steps < maxSteps; steps++ {
		if tm.head < 0 || tm.head >= TapeSize {
			return tm.fail(steps, fmt.Sprintf("head moved out of bounds (position %d)", tm.head))
		}

		symbol := tm.tape[tm.head]
		state := stateName(tm.state)

		cell, ok := tm.config.TransitionTable[symbol][state]
		if !ok {
			return tm.fail(steps, fmt.Sprintf("no transition defined for symbol '%s' in state '%s'", symbol, state))
		}

		switch cell.Type {
		case CellHalt:
			return ExecResult{Tape: tm.tapeString(), Halted: true, Steps: steps}
		case CellErr:
			return ExecResult{Tape: tm.tapeString(), Halted: true, Error: true, Steps: steps, Message: "machine halted in error state"}
		}

		tm.tape[tm.head] = cell.Write

		switch cell.Dir {
		case "R":
			tm.head++
		case "L":
			tm.head--
		case "-":
		default:
			return tm.fail(steps, fmt.Sprintf("invalid direction '%s'", cell.Dir))
		}

		tm.state = cell.State
	}

	return ExecResult{Tape: tm.tapeString(), Steps: maxSteps}
}

// clears the tape and loads input so that head ais on either first or last symbol
func (tm *TuringMachine) load(input string) error {
	symbols := strings.Split(input, "")

	first := StartPos
	if !tm.config.StartFromLeft {
		first = StartPos - len(symbols) + 1
	}
	if first < 0 || first+len(symbols) > TapeSize {
		return fmt.Errorf("input of length %d does not fit on the tape", len(symbols))
	}

	for i := range tm.tape {
		tm.tape[i] = Blank
	}

	for i, s := range symbols {
		if !tm.config.isValidSymbol(s) {
			return fmt.Errorf("invalid input symbol '%s'", s)
		}
		tm.tape[first+i] = s
	}

	tm.head = StartPos
	tm.state = 0
	return nil
}

func (tm *TuringMachine) fail(steps int, message string) ExecResult {
	return ExecResult{Tape: tm.tapeString(), Error: true, Steps: steps, Message: message}
}

func (tm *TuringMachine) tapeString() string {
	return strings.Join(tm.tape, "")
}
