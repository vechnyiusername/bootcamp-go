package bootcamp

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}

	isNegative := n < 0
	if isNegative {
		n = -n
	}

	result := ""
	for n > 0 {
		remainder := n % 10
		result = string(remainder+'0') + result
		n /= 10
	}

	if isNegative {
		result = "-" + result
	}
	return result
}
