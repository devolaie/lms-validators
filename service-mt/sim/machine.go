package sim

import (
	"fmt"
	"strings"
)

const (
	TapeSize = 99
	Blank    = "#"
)

type TuringMachine struct {
	config *TMConfig
	tape   []string
	head   int
	state  int
}

func NewTuringMachine(config *TMConfig) *TuringMachine {
	return &TuringMachine{
		config: config,
		tape:   make([]string, TapeSize),
		head:   0,
		state:  0,
	}
}

func (tm *TuringMachine) Execute(input string, maxSteps int) (string, bool, bool, int, string) {
	for i := range tm.tape {
		tm.tape[i] = Blank
	}

	for _, ch := range input {
		symbol := string(ch)
		if !tm.config.isValidSymbol(symbol) {
			return "", false, true, 0, fmt.Sprintf("invalid input symbol '%s'", symbol)
		}
	}

	dataStart := 49

	if tm.config.StartFromLeft {
		for i, ch := range input {
			pos := dataStart + i
			if pos >= 0 && pos < TapeSize {
				tm.tape[pos] = string(ch)
			}
		}
		tm.head = dataStart
	} else {
		for i, ch := range input {
			pos := dataStart + i
			if pos >= 0 && pos < TapeSize {
				tm.tape[pos] = string(ch)
			}
		}
		tm.head = dataStart + len(input) - 1
		if tm.head >= TapeSize {
			tm.head = TapeSize - 1
		}
	}

	tm.state = 0
	steps := 0

	for steps < maxSteps {
		if tm.head < 0 || tm.head >= TapeSize {
			return tm.getTapeString(), false, true, steps,
				fmt.Sprintf("head moved out of bounds (position %d)", tm.head)
		}

		currentSymbol := tm.tape[tm.head]
		currentStateName := fmt.Sprintf("q%d", tm.state)

		transition, exists := tm.getTransition(currentSymbol, currentStateName)
		if !exists {
			return tm.getTapeString(), false, true, steps,
				fmt.Sprintf("no transition defined for symbol '%s' in state '%s'", currentSymbol, currentStateName)
		}

		if transition.Type == "HLT" {
			return tm.getTapeString(), true, false, steps, ""
		}

		if transition.Type == "ERR" {
			return tm.getTapeString(), true, true, steps, "machine halted in error state"
		}

		tm.tape[tm.head] = transition.Write

		switch transition.Dir {
		case "R":
			tm.head++
		case "L":
			tm.head--
		case "-":
		default:
			return tm.getTapeString(), false, true, steps,
				fmt.Sprintf("invalid direction '%s'", transition.Dir)
		}

		tm.state = transition.State

		steps++
	}

	return tm.getTapeString(), false, false, steps, ""
}

func (tm *TuringMachine) getTransition(symbol, state string) (Cell, bool) {
	if symbolMap, exists := tm.config.TransitionTable[symbol]; exists {
		if cell, exists := symbolMap[state]; exists {
			return cell, true
		}
	}
	return Cell{}, false
}

func (tm *TuringMachine) getTapeString() string {
	var builder strings.Builder
	for _, symbol := range tm.tape {
		builder.WriteString(symbol)
	}
	return builder.String()
}
