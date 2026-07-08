package piscine

import "github.com/01-edu/z01"

// PrintNbrBase prints an integer in the given base if the base is valid
func PrintNbrBase(nbr int, base string) {
	// Check if the base is valid
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		if nbr == -9223372036854775808 { // edge case for min int64
			// manually handle to avoid overflow
			PrintNbrBase(-(nbr / baseLen), base)
			z01.PrintRune(rune(base[-(nbr % baseLen)]))
			return
		}
		nbr = -nbr
	}

	printBase(nbr, base, baseLen)
}

// Recursive helper to print number in base
func printBase(n int, base string, baseLen int) {
	if n >= baseLen {
		printBase(n/baseLen, base, baseLen)
	}
	z01.PrintRune(rune(base[n%baseLen]))
}

// Checks if the base is valid
func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return false
			}
		}
	}
	return true
}
