package sim

import (
	"fmt"
	"strconv"
	"strings"
)

var opcodes = map[string]int{
	"MOV A,B": 0x78,
	"MOV B,A": 0x47,
	"MOV A,C": 0x79,
	"MOV C,A": 0x4F,
	"MVI A":   0x3E,
	"MVI B":   0x06,
	"MVI C":   0x0E,
	"ADD B":   0x80,
	"ADD C":   0x81,
	"SUB B":   0x90,
	"SUB C":   0x91,
	"INR A":   0x3C,
	"DCR A":   0x3D,
	"HLT":     0x76,
}

func CompileCode(code string) (map[int]int, error) {
	memory := make(map[int]int)
	lines := strings.Split(code, "\n")
	address := 0

	for lineNum, line := range lines {
		// remove comments
		if idx := strings.Index(line, ";"); idx != -1 {
			line = line[:idx]
		}

		trimmed := strings.TrimSpace(strings.ToUpper(line))
		if trimmed == "" {
			continue
		}

		matched := false
		for mnemonic, opcode := range opcodes {
			if strings.HasPrefix(trimmed, mnemonic) {
				memory[address] = opcode
				address++

				if strings.HasPrefix(mnemonic, "MVI") {
					parts := strings.Split(trimmed, ",")
					if len(parts) != 2 {
						return nil, fmt.Errorf("line %d: invalid MVI instruction format", lineNum+1)
					}

					valueStr := strings.TrimSpace(parts[1])
					// remove comments
					if idx := strings.Index(valueStr, ";"); idx != -1 {
						valueStr = valueStr[:idx]
						valueStr = strings.TrimSpace(valueStr)
					}

					value, err := parseValue(valueStr)
					if err != nil {
						return nil, fmt.Errorf("line %d: %w", lineNum+1, err)
					}

					memory[address] = value & 0xFF
					address++
				}

				matched = true
				break
			}
		}

		if !matched {
			return nil, fmt.Errorf("line %d: unknown instruction '%s'", lineNum+1, trimmed)
		}
	}

	return memory, nil
}

func parseValue(s string) (int, error) {
	s = strings.TrimSpace(s)

	if strings.HasPrefix(s, "0X") || strings.HasPrefix(s, "0x") {
		val, err := strconv.ParseInt(s[2:], 16, 32)
		if err != nil {
			return 0, fmt.Errorf("invalid hex value '%s'", s)
		}
		return int(val), nil
	}

	val, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid decimal value '%s'", s)
	}
	return int(val), nil
}
