package sim

// "11" -> "111"
func appendOneMachine() *TMConfig {
	return &TMConfig{
		AllowedSymbols: "1",
		NumStates:      2,
		StartFromLeft:  true,
		TransitionTable: map[string]map[string]Cell{
			"1": {
				"q0": {Type: CellWork, State: 0, Write: "1", Dir: "R"},
				"q1": {Type: CellHalt},
			},
			Blank: {
				"q0": {Type: CellWork, State: 1, Write: "1", Dir: "-"},
				"q1": {Type: CellHalt},
			},
		},
	}
}

func singleStateMachine(cell Cell) *TMConfig {
	return &TMConfig{
		AllowedSymbols: "1",
		NumStates:      1,
		StartFromLeft:  true,
		TransitionTable: map[string]map[string]Cell{
			"1":   {"q0": cell},
			Blank: {"q0": cell},
		},
	}
}
