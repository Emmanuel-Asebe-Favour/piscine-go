package piscine

func LoafOfBread(str string) string {
	if len(str) == 0 {
		return "\n"
	}

	if len(str) < 5 {
		return "Invalid Output\n"
	}

	var result string
	count := 0

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			continue
		}

		result += string(str[i])
		count++

		if count == 5 {
			count = 0
			result += " "
			if i+1 < len(str) {
				i++
			}
		}
	}

	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	result += "\n"
	return result
}
