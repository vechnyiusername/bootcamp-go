package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

func intToRunes(num int) []rune {
	if num == 0 {
		return []rune{'0'}
	}

	isNegative := num < 0
	if isNegative {
		num = -num
	}

	var runes []rune
	for num > 0 {
		digit := num % 10
		runes = append([]rune{rune(digit + '0')}, runes...)
		num /= 10
	}

	if isNegative {
		runes = append([]rune{'-'}, runes...)
	}

	return runes
}

func main() {
	var num1 int
	var num2 int
	fmt.Scanf("%d %d", &num1, &num2)

	num3 := num1 + num2
	for _, r := range intToRunes(num3) {
		ap.PutRune(r)
	}
	ap.PutRune(' ')

	num3 = num1 - num2
	if num3 < 0 {
		num3 = -num3
		ap.PutRune('-')
	}
	for _, r := range intToRunes(num3) {
		ap.PutRune(r)
	}
	ap.PutRune(' ')

	num3 = num1 * num2
	for _, r := range intToRunes(num3) {
		ap.PutRune(r)
	}
	ap.PutRune(' ')

	if num2 == 0 {
		ap.PutRune('F')
	} else {
		num3 = num1 / num2
		for _, r := range intToRunes(num3) {
			ap.PutRune(r)
		}
	}
}
