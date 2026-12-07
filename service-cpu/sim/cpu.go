package sim

import "fmt"

const MaxSteps = 1000

// runs program
// empty memory [0] -> unsupported opcode -> err
func Execute(s *CPUState, maxSteps int) error {
	for step := 0; step < maxSteps; step++ {
		pc := s.Registers["PC"]
		opcode := s.Memory[pc]

		if opcode == opHLT {
			return nil
		}

		in, ok := byOpcode[opcode]
		if !ok {
			if opcode == 0 {
				return fmt.Errorf("reached empty memory at PC=0x%04X (HLT missing?)", pc)
			}
			return fmt.Errorf("unknown opcode 0x%02X at PC=0x%04X", opcode, pc)
		}

		value := 0
		if in.immediate {
			value = s.Memory[(pc+1)&0xFFF]
		}
		s.Registers["PC"] = (pc + in.size()) & 0xFFFF
		in.exec(s, value)
	}

	return fmt.Errorf("no HLT within %d steps", maxSteps)
}
