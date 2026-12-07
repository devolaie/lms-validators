package sim

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// snapshot of the CPU
type CPUState struct {
	Memory      Memory         `json:"memory"`
	Registers   map[string]int `json:"registers"`   // B, C, D, E, H, L, SP, PC
	Accumulator map[string]int `json:"accumulator"` // A, ALatch, Temp
	Flags       map[string]int `json:"flags"`       // Z, S, P, CY, AC
}

// addr -> byte value
type Memory map[int]int

func (m *Memory) UnmarshalJSON(data []byte) error {
	var raw map[string]int
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*m = make(Memory, len(raw))
	for key, value := range raw {
		addr, err := parseNumber(key)
		if err != nil {
			return fmt.Errorf("memory address: %w", err)
		}
		(*m)[addr] = value
	}
	return nil
}

// returns a CPUState with maps allocated
// copies values from initial
func newState(initial CPUState) *CPUState {
	return &CPUState{
		Memory:      copyMap(initial.Memory),
		Registers:   copyMap(initial.Registers),
		Accumulator: copyMap(initial.Accumulator),
		Flags:       copyMap(initial.Flags),
	}
}

func copyMap[K comparable](m map[K]int) map[K]int {
	c := make(map[K]int, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

// reads 8-bit register
func (s *CPUState) reg(name string) int {
	if name == "A" {
		return s.Accumulator["A"]
	}
	return s.Registers[name]
}

// sets register value
func (s *CPUState) setReg(name string, value int) {
	value &= 0xFF

	if name == "A" {
		s.Accumulator["A"] = value
	} else {
		s.Registers[name] = value
	}
}

func (s *CPUState) setFlag(name string, set bool) {
	if set {
		s.Flags[name] = 1
	} else {
		s.Flags[name] = 0
	}
}

func (s *CPUState) setZSP(result int) {
	v := uint8(result)
	s.setFlag("Z", v == 0)
	s.setFlag("S", v&0x80 != 0)
	s.setFlag("P", bits.OnesCount8(v)%2 == 0)
}

func parseNumber(s string) (int, error) {
	digits, base := strings.TrimSpace(s), 10

	if len(digits) > 2 && strings.EqualFold(digits[:2], "0x") {
		digits, base = digits[2:], 16
	}

	n, err := strconv.ParseInt(digits, base, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid number '%s'", s)
	}

	return int(n), nil
}
