package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	start := -1

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			if start != -1 {
				summary[str[start:i]]++
				start = -1
			}
		} else {
			if start == -1 {
				start = i
			}
		}
	}

	// Handle the last word if exists
	if start != -1 {
		summary[str[start:]]++
	}

	return summary
}
