package piscine

func sqrtHelper(nb, i int) int {
	if i*i == nb {
		return i
	}
	if i*i > nb {
		return 0
	}
	return sqrtHelper(nb, i+1)
}

func Sqrt(nb int) int {
	if nb < 0 {
		return 0
	}
	return sqrtHelper(nb, 0)
}
