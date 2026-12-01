package sim

import (
	"fmt"
	"strings"
)

type TMConfig struct {
	AllowedSymbols  string                     `json:"allowedSymbols"`
	NumStates       int                        `json:"numStates"`
	StartFromLeft   bool                       `json:"startFromLeft"`
	TransitionTable map[string]map[string]Cell `json:"transitionTable"`
}

type Cell struct {
	Type  string `json:"type"`
	State int    `json:"state"`
	Write string `json:"write"`
	Dir   string `json:"dir"`
}

type TestCase struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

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

type ValidationResponse struct {
	TotalTests  int          `json:"totalTests"`
	PassedTests int          `json:"passedTests"`
	FailedTests int          `json:"failedTests"`
	Results     []TestResult `json:"results"`
}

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

	symbols := []string{"#"}
	for _, s := range c.AllowedSymbols {
		symbols = append(symbols, string(s))
	}

	for _, symbol := range symbols {
		if _, exists := c.TransitionTable[symbol]; !exists {
			return fmt.Errorf("missing transition table entry for symbol '%s'", symbol)
		}

		states := c.TransitionTable[symbol]
		for i := 0; i < c.NumStates; i++ {
			stateName := fmt.Sprintf("q%d", i)
			if _, exists := states[stateName]; !exists {
				return fmt.Errorf("missing transition for symbol '%s' in state '%s'", symbol, stateName)
			}

			cell := states[stateName]
			if cell.Type == "work" {
				// validate direction
				if cell.Dir != "R" && cell.Dir != "L" && cell.Dir != "-" {
					return fmt.Errorf("invalid direction '%s' for symbol '%s' state '%s'", cell.Dir, symbol, stateName)
				}

				// validate target state
				if cell.State < 0 || cell.State >= c.NumStates {
					return fmt.Errorf("invalid target state %d for symbol '%s' state '%s'", cell.State, symbol, stateName)
				}

				// validate write symbol
				if !c.isValidSymbol(cell.Write) {
					return fmt.Errorf("invalid write symbol '%s' for symbol '%s' state '%s'", cell.Write, symbol, stateName)
				}
			}
		}
	}

	return nil
}

func (c *TMConfig) isValidSymbol(symbol string) bool {
	if symbol == "#" {
		return true
	}
	return strings.Contains(c.AllowedSymbols, symbol)
}
