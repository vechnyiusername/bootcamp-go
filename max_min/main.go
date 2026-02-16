package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

func reverseInt(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func splitToDigits(n int) []int {
	var ret []int

	for n != 0 {
		ret = append(ret, n%10)
		n /= 10
	}

	return ret
}

func printNum(n int) {
	isNegative := false

	if n == 0 {
		ap.PutRune('0')
	}
	if n < 0 {
		n *= -1
		isNegative = true
	}

	digits := splitToDigits(n)
	reverseInt(digits)
	if isNegative {
		ap.PutRune('-')
	}

	for i := 0; i < len(digits); i++ {
		ap.PutRune(rune('0' + digits[i]))
	}
}

func maxValue(arr []int) int {
	max := arr[0]
	for i := 1; i < len(arr); i++ {
		if max < arr[i] {
			max = arr[i]
		}
	}
	return max
}

func minValue(arr []int) int {
	min := arr[0]
	for i := 1; i < len(arr); i++ {
		if min > arr[i] {
			min = arr[i]
		}
	}
	return min
}

func main() {
	var array []int
	var size int

	fmt.Scanf("%d", &size)
	if size > 20 {
		size = 20
	}
	for i := 0; i < size; i++ {
		var temp int
		fmt.Scanf("%d", &temp)
		array = append(array, temp)
	}

	printNum(maxValue(array))
	ap.PutRune(' ')
	printNum(minValue(array))
}
