package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)
	word := ""

	for i, ch := range str {
		if ch != ' ' {
			word += string(ch)
		}

		if ch == ' ' || i == len(str)-1 {
			if word != "" {
				result[word]++
				word = ""
			}
		}
	}

	return result
}
