package bootcamp

func ConvertBaseNbr(n string, base string) int {
	if len(base) < 2 {
		return -1
	}
	tmp := map[rune]int{}
	baseMap := map[rune]int{}
	for i, c := range base {
		if tmp[c] == 0 {
			tmp[c] = 1
		} else {
			return -1
		}
		baseMap[c] = i + 1
	}
	val := 0
	for _, c := range n {
		if baseMap[c] == 0 {
			return -1
		}
		val = val*len(base) + baseMap[c] - 1
	}

	return val
}
