package sim

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

// result of checking final state against expected values (instructor defined)
type Comparison struct {
	Checked    int
	Mismatches []string
}

// % of matching values
func (c Comparison) Score() int {
	if c.Checked == 0 {
		return 100
	}

	return (c.Checked - len(c.Mismatches)) * 100 / c.Checked
}

// only values in expected are checked
func Compare(actual *CPUState, expected CPUState) Comparison {
	var c Comparison
	check(&c, expected.Registers, actual.Registers, func(k string) string { return "Register " + k }, hexValue)
	check(&c, expected.Accumulator, actual.Accumulator, func(k string) string { return "Accumulator " + k }, hexValue)
	check(&c, expected.Flags, actual.Flags, func(k string) string { return "Flag " + k }, decValue)
	check(&c, expected.Memory, actual.Memory, func(a int) string { return fmt.Sprintf("Memory[0x%04X]", a) }, hexValue)
	return c
}

func check[K cmp.Ordered](c *Comparison, expected, actual map[K]int, name func(K) string, format func(int) string) {
	for _, key := range slices.Sorted(maps.Keys(expected)) {
		c.Checked++
		if expect, was := expected[key], actual[key]; expect != was {
			c.Mismatches = append(c.Mismatches,
				fmt.Sprintf("%s: expected %s, was %s", name(key), format(expect), format(was)))
		}
	}
}

func hexValue(v int) string { return fmt.Sprintf("0x%02X (%d)", v, v) }
func decValue(v int) string { return fmt.Sprintf("%d", v) }
