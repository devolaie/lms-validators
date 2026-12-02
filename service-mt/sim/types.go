package sim

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// cell types from transition table
const (
	CellWork = "work"
	CellHalt = "HLT"
	CellErr  = "ERR"
)

// student's machine exported by frontend module
// cells are identified by symbol under the head and state name ("q0", "q1", ...)
type TMConfig struct {
	AllowedSymbols  string                     `json:"allowedSymbols"`
	NumStates       int                        `json:"numStates"`
	StartFromLeft   bool                       `json:"startFromLeft"`
	TransitionTable map[string]map[string]Cell `json:"transitionTable"`
}

// single transition
// state, write, dir for CellWork
type Cell struct {
	Type  string `json:"type"`
	State int    `json:"state"`
	Write string `json:"write"`
	Dir   string `json:"dir"` // L/R/-
}

// test case defined by instructor
// input -> starting tape
// output -> tape expected after the machine halts
// leading/trailing blanks are ignored when comparing
type TestCase struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

// single test result
type TestResult struct {
	TestNumber   int    `json:"testNumber"`
	Input        string `json:"input"`
	Expected     string `json:"expected"`
	ActualOutput string `json:"actualOutput"`
	Passed       bool   `json:"passed"`
	Message      string `json:"message"`
	Steps        int    `json:"steps"`
	Halted       bool   `json:"halted"`
	Error        bool   `json:"error"`
}

// response stored by the server
type ValidationResponse struct {
	TotalTests  int          `json:"totalTests"`
	PassedTests int          `json:"passedTests"`
	FailedTests int          `json:"failedTests"`
	Results     []TestResult `json:"results"`
}

// checks if the machine is valid to be run
// - table covers every [symbol, state] pair
// - every cell writes a valid symbol
// - every cell moves in a valid direction
// - every cell points to an existing state
func (c *TMConfig) Validate() error {
	if c.AllowedSymbols == "" {
		return fmt.Errorf("allowedSymbols cannot be empty")
	}

	if c.NumStates < 1 {
		return fmt.Errorf("numStates must be at least 1")
	}

	if c.TransitionTable == nil {
		return fmt.Errorf("transitionTable cannot be nil")
	}

	for _, symbol := range c.symbols() {
		states, ok := c.TransitionTable[symbol]
		if !ok {
			return fmt.Errorf("missing transition table entry for symbol '%s'", symbol)
		}

		for i := 0; i < c.NumStates; i++ {
			name := stateName(i)
			cell, ok := states[name]
			if !ok {
				return fmt.Errorf("missing transition for symbol '%s' in state '%s'", symbol, name)
			}

			if err := c.validateCell(cell); err != nil {
				return fmt.Errorf("symbol '%s', state '%s': %w", symbol, name, err)
			}
		}
	}

	return nil
}

func (c *TMConfig) validateCell(cell Cell) error {
	switch cell.Type {
	case CellHalt, CellErr:
		return nil
	case CellWork:
		if cell.Dir != "R" && cell.Dir != "L" && cell.Dir != "-" {
			return fmt.Errorf("invalid direction '%s'", cell.Dir)
		}
		if cell.State < 0 || cell.State >= c.NumStates {
			return fmt.Errorf("invalid target state %d", cell.State)
		}
		if !c.isValidSymbol(cell.Write) {
			return fmt.Errorf("invalid write symbol '%s'", cell.Write)
		}
		return nil
	default:
		return fmt.Errorf("unknown cell type '%s'", cell.Type)
	}
}

// returns every symbol a machine can read
// blank + all allowed
func (c *TMConfig) symbols() []string {
	symbols := []string{Blank}
	for _, r := range c.AllowedSymbols {
		symbols = append(symbols, string(r))
	}
	return symbols
}

// checks if a symbol can be used
func (c *TMConfig) isValidSymbol(symbol string) bool {
	if utf8.RuneCountInString(symbol) != 1 {
		return false
	}
	return symbol == Blank || strings.Contains(c.AllowedSymbols, symbol)
}

func stateName(i int) string {
	return fmt.Sprintf("q%d", i)
}
