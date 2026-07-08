package piscine

func ActiveBits(n int) int {
	count := 0
	// Convert to unsigned to handle negative numbers properly
	un := uint(n)

	for un != 0 {
		count++
		un &= un - 1 // This clears the lowest set bit
	}
	return count
}
