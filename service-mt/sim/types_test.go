package sim

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name      string
		modify    func(c *TMConfig) // breaks a machine
		expectErr string            // err substring
	}{
		{
			name:   "valid machine",
			modify: func(c *TMConfig) {},
		},
		{
			name:      "no allowed symbols",
			modify:    func(c *TMConfig) { c.AllowedSymbols = "" },
			expectErr: "allowedSymbols cannot be empty",
		},
		{
			name:      "missing symbol row",
			modify:    func(c *TMConfig) { delete(c.TransitionTable, Blank) },
			expectErr: "missing transition table entry for symbol '#'",
		},
		{
			name:      "missing state",
			modify:    func(c *TMConfig) { delete(c.TransitionTable["1"], "q1") },
			expectErr: "missing transition for symbol '1' in state 'q1'",
		},
		{
			name:      "empty write symbol",
			modify:    func(c *TMConfig) { c.TransitionTable["1"]["q0"] = Cell{Type: CellWork, Write: "", Dir: "R"} },
			expectErr: "invalid write symbol ''",
		},
		{
			name: "multi-character write symbol",
			modify: func(c *TMConfig) {
				c.AllowedSymbols = "01"
				c.TransitionTable["0"] = map[string]Cell{"q0": {Type: CellHalt}, "q1": {Type: CellHalt}}
				c.TransitionTable["1"]["q0"] = Cell{Type: CellWork, Write: "01", Dir: "R"}
			},
			expectErr: "invalid write symbol '01'",
		},
		{
			name:      "target state out of range",
			modify:    func(c *TMConfig) { c.TransitionTable["1"]["q0"] = Cell{Type: CellWork, State: 5, Write: "1", Dir: "R"} },
			expectErr: "invalid target state 5",
		},
		{
			name:      "unknown cell type",
			modify:    func(c *TMConfig) { c.TransitionTable["1"]["q0"] = Cell{Type: "FOO"} },
			expectErr: "unknown cell type 'FOO'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := appendOneMachine()
			tt.modify(config)

			err := config.Validate()

			if tt.expectErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			if err == nil || !strings.Contains(err.Error(), tt.expectErr) {
				t.Fatalf("err = %v, expected error containing %q", err, tt.expectErr)
			}
		})
	}
}
