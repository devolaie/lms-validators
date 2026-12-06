package sim

import (
	"fmt"
)

// one supported instruction based on 8080 processor

type instruction struct {
	mnemonic  string
	opcode    int
	immediate bool
	exec      func(s *CPUState, value int)
}

const opHLT = 0x76

var instructions = []instruction{
	mov("A", "B", 0x78),
	mov("B", "A", 0x47),
	mov("A", "C", 0x79),
	mov("C", "A", 0x4F),

	mvi("A", 0x3E),
	mvi("B", 0x06),
	mvi("C", 0x0E),

	add("B", 0x80),
	add("C", 0x81),

	sub("B", 0x90),
	sub("C", 0x91),

	inr("A", 0x3C),
	dcr("A", 0x3D),
	{mnemonic: "HLT", opcode: opHLT},
}

var (
	byMnemonic = map[string]instruction{}
	byOpcode   = map[int]instruction{}
)

func init() {
	for _, in := range instructions {
		if _, exists := byOpcode[in.opcode]; exists {
			panic(fmt.Sprintf("duplicate opcode 0x%02X (%s)", in.opcode, in.mnemonic))
		}
		byMnemonic[in.mnemonic] = in
		byOpcode[in.opcode] = in
	}
}

// bytes in memory
func (in instruction) size() int {
	if in.immediate {
		return 2
	}
	return 1
}

// MOV dst, src
// copies src value to dst
// flags - none
func mov(dst, src string, opcode int) instruction {
	return instruction{
		mnemonic: "MOV " + dst + "," + src,
		opcode:   opcode,
		exec:     func(s *CPUState, _ int) { s.setReg(dst, s.reg(src)) },
	}
}

// MVI dst, value
// loads immediate byte
// flags - none
func mvi(dst string, opcode int) instruction {
	return instruction{
		mnemonic:  "MVI " + dst,
		opcode:    opcode,
		immediate: true,
		exec:      func(s *CPUState, value int) { s.setReg(dst, value) },
	}
}

// ADD src
// A = A + src
// flags - all
func add(src string, opcode int) instruction {
	return instruction{
		mnemonic: "ADD " + src,
		opcode:   opcode,
		exec: func(s *CPUState, _ int) {
			a, b := s.reg("A"), s.reg(src)
			result := a + b
			s.setReg("A", result)
			s.setZSP(result)
			s.setFlag("CY", result > 0xFF)
			s.setFlag("AC", (a&0xF)+(b&0xF) > 0xF)
		},
	}
}

// SUB src
// A = A - src
// flags - all
func sub(src string, opcode int) instruction {
	return instruction{
		mnemonic: "SUB " + src,
		opcode:   opcode,
		exec: func(s *CPUState, _ int) {
			a, b := s.reg("A"), s.reg(src)
			result := a - b
			s.setReg("A", result)
			s.setZSP(result)
			s.setFlag("CY", result < 0)
			s.setFlag("AC", (a&0xF)+(^b&0xF)+1 > 0xF)
		},
	}
}

// INR reg
// increments reg
// flags - Z, S, P, AC
func inr(reg string, opcode int) instruction {
	return instruction{
		mnemonic: "INR " + reg,
		opcode:   opcode,
		exec: func(s *CPUState, _ int) {
			v := s.reg(reg)
			s.setReg(reg, v+1)
			s.setZSP(v + 1)
			s.setFlag("AC", v&0xF == 0xF)
		},
	}
}

// DCR reg
// decrements reg
// flags - Z, S, P, AC
func dcr(reg string, opcode int) instruction {
	return instruction{
		mnemonic: "DCR " + reg,
		opcode:   opcode,
		exec: func(s *CPUState, _ int) {
			v := s.reg(reg)
			s.setReg(reg, v-1)
			s.setZSP(v - 1)
			s.setFlag("AC", v&0xF != 0)
		},
	}
}
