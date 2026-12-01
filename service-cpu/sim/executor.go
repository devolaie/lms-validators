package sim

import (
	"fmt"
)

func ExecuteProgram(state *CPUState, maxSteps int) error {
	steps := 0

	for steps < maxSteps {
		pc := state.Registers["PC"]
		opcode, exists := state.Memory[pc]
		if !exists {
			return fmt.Errorf("no instruction at PC=%04X", pc)
		}

		if opcode == 0x76 {
			return nil
		}

		if err := executeInstruction(state, opcode); err != nil {
			return fmt.Errorf("at PC=%04X: %w", pc, err)
		}

		steps++
	}

	return fmt.Errorf("maximum steps exceeded (infinite loop?)")
}

func executeInstruction(state *CPUState, opcode int) error {
	// Ensure state is initialized
	if state.Registers == nil {
		state.Registers = make(map[string]int)
	}
	if state.Accumulator == nil {
		state.Accumulator = make(map[string]int)
	}
	if state.Flags == nil {
		state.Flags = make(map[string]int)
	}
	if state.Memory == nil {
		state.Memory = make(map[int]int)
	}

	pc := state.Registers["PC"]
	state.Registers["PC"] = (pc + 1) & 0xFFFF

	switch opcode {
	// MOV instructions
	case 0x78: // MOV A,B
		state.Accumulator["A"] = state.Registers["B"]
	case 0x47: // MOV B,A
		state.Registers["B"] = state.Accumulator["A"]
	case 0x79: // MOV A,C
		state.Accumulator["A"] = state.Registers["C"]
	case 0x4F: // MOV C,A
		state.Registers["C"] = state.Accumulator["A"]

	// MVI instructions
	case 0x3E, 0x06, 0x0E: // MVI A/B/C, data
		pc := state.Registers["PC"]
		data := state.Memory[pc] // return 0 if not exists
		state.Registers["PC"] = (pc + 1) & 0xFFFF

		switch opcode {
		case 0x3E:
			state.Accumulator["A"] = data & 0xFF
		case 0x06:
			state.Registers["B"] = data & 0xFF
		case 0x0E:
			state.Registers["C"] = data & 0xFF
		}

	// ADD instructions
	case 0x80: // ADD B
		result := state.Accumulator["A"] + state.Registers["B"]
		state.Accumulator["A"] = result & 0xFF
		updateFlags(state, result)
	case 0x81: // ADD C
		result := state.Accumulator["A"] + state.Registers["C"]
		state.Accumulator["A"] = result & 0xFF
		updateFlags(state, result)

	// SUB instructions
	case 0x90: // SUB B
		result := state.Accumulator["A"] - state.Registers["B"]
		state.Accumulator["A"] = result & 0xFF
		updateFlags(state, result)
	case 0x91: // SUB C
		result := state.Accumulator["A"] - state.Registers["C"]
		state.Accumulator["A"] = result & 0xFF
		updateFlags(state, result)

	// Increment/Decrement
	case 0x3C: // INR A
		result := state.Accumulator["A"] + 1
		state.Accumulator["A"] = result & 0xFF
		updateFlags(state, result)
	case 0x3D: // DCR A
		result := state.Accumulator["A"] - 1
		state.Accumulator["A"] = result & 0xFF
		updateFlags(state, result)

	default:
		return fmt.Errorf("unknown opcode 0x%02X", opcode)
	}

	return nil
}

func updateFlags(state *CPUState, result int) {
	value := result & 0xFF

	// Zero flag
	if value == 0 {
		state.Flags["Z"] = 1
	} else {
		state.Flags["Z"] = 0
	}

	// Sign flag
	if (value & 0x80) != 0 {
		state.Flags["S"] = 1
	} else {
		state.Flags["S"] = 0
	}

	// Carry flag
	if result > 0xFF || result < 0 {
		state.Flags["CY"] = 1
	} else {
		state.Flags["CY"] = 0
	}

	state.Flags["P"] = 0
	state.Flags["AC"] = 0
}
