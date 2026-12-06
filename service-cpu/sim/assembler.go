package sim

import (
	"fmt"
	"strings"
)

// machine code
// starts at memory[0]
type Program struct {
	Bytes map[int]int
	Size  int
}

// source -> machine code
// case insensitive
// ; comment
// operands are comma separated (MOV A, B)
func Assemble(source string) (Program, error) {
	program := Program{Bytes: map[int]int{}}

	for i, line := range strings.Split(source, "\n") {
		// strip comments
		if idx := strings.IndexByte(line, ';'); idx >= 0 {
			line = line[:idx]
		}

		// case insensitive
		line = strings.ToUpper(strings.TrimSpace(line))
		if line == "" {
			continue
		}

		in, value, err := parseLine(line)
		if err != nil {
			return Program{}, fmt.Errorf("line %d: %w", i+1, err)
		}

		program.Bytes[program.Size] = in.opcode

		if in.immediate {
			program.Bytes[program.Size+1] = value
		}

		program.Size += in.size()
	}

	return program, nil
}

// resolves a single line
func parseLine(line string) (instruction, int, error) {
	op, rest := line, ""
	if i := strings.IndexAny(line, " \t"); i >= 0 {
		op, rest = line[:i], strings.TrimSpace(line[i+1:])
	}

	var operands []string
	if rest != "" {
		for _, operand := range strings.Split(rest, ",") {
			operands = append(operands, strings.TrimSpace(operand))
		}
	}

	// all operands are part of mnemonic -- MOV A, B
	if in, ok := byMnemonic[mnemonic(op, operands)]; ok {
		if in.immediate {
			return instruction{}, 0, fmt.Errorf("%s expects a value", in.mnemonic)
		}
		return in, 0, nil
	}

	// last operand is an immediate -- MVI A, 5
	if n := len(operands); n > 0 {
		if in, ok := byMnemonic[mnemonic(op, operands[:n-1])]; ok && in.immediate {
			value, err := parseNumber(operands[n-1])
			if err != nil {
				return instruction{}, 0, err
			}

			if value < 0 || value > 0xFF {
				return instruction{}, 0, fmt.Errorf("value %d does not fit in a byte", value)
			}

			return in, value, nil
		}
	}

	return instruction{}, 0, fmt.Errorf("unknown instruction '%s'", line)
}

func mnemonic(op string, operands []string) string {
	if len(operands) == 0 {
		return op
	}

	return op + " " + strings.Join(operands, ",")
}
