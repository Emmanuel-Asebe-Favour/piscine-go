package piscine

func Join(strs []string, sep string) string {
	// Initialize an empty string to hold the result
	result := ""

	// Loop through the slice of strings
	for i, str := range strs {
		// If it's not the first element, add the separator first
		if i > 0 {
			result += sep
		}
		// Add the string to the result
		result += str
	}

	return result
}
