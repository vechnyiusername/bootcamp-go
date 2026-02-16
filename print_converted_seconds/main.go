package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func main() {
	if len(os.Args) < 2 {
		PrintLn("NV")
		return
	}
	var time int = Atoi(os.Args[1])
	var time32 int32 = int32(time) // [-2147483648, 2147483648)
	if time != int(time32) || time < 0 {
		PrintLn("NV")
		return
	}

	// Handle the case when time is zero
	if time == 0 {
		PrintLn("0s")
		return
	}

	var times []int
	times = append(times, GetDays(time), GetHours(time), GetMinutes(time), GetSeconds(time))
	names := []rune{'d', 'h', 'm', 's'}
	for i, el := range times {
		if el != 0 {
			PutNumber(el)
			ap.PutRune(names[i])
			if i < 3 {
				ap.PutRune(' ')
			}
		}
	}
	ap.PutRune('\n')
}

func Print(s string) {
	for _, c := range s {
		ap.PutRune(c)
	}
}

func PrintLn(s string) {
	Print(s + "\n")
}

func Atoi(s string) int {
	IsNumeric := func(s string) bool {
		signed := false
		for _, c := range s {
			if !(c >= '0' && c <= '9') {
				if signed {
					return false
				}
				if c == '+' || c == '-' {
					signed = true
					continue
				}
				return false
			}
		}
		return true
	}
	var num int = 0
	if !IsNumeric(s) {
		return num
	}
	var negative bool = s[0] == '-'
	_ = negative
	for i, c := range s {
		if c == '-' || c == '+' {
			if i != 0 {
				return 0
			}
			continue
		}
		num = num*10 + int(c-'0')
		if negative {
			num -= int(c-'0') * 2
		}
	}
	return num
}

func PutNumber(n int) {
	digits := []rune("0123456789")
	if n < 0 {
		n *= -1
		ap.PutRune('-')
	}
	if n < 10 {
		ap.PutRune(digits[n])
		return
	}
	PutNumber(n / 10)

	ap.PutRune(digits[n%10])
}

func GetDays(s int) int {
	return s / 86400
}

func GetHours(s int) int {
	s -= GetDays(s) * 86400
	return s / 3600
}

func GetMinutes(s int) int {
	s -= GetDays(s)*86400 + GetHours(s)*3600
	return s / 60
}

func GetSeconds(s int) int {
	s -= GetDays(s)*86400 + GetHours(s)*3600 + GetMinutes(s)*60
	return s
}

// /app
// === RUN   TestPrintConvertedSeconds
// input:[]string{"0"}
// actual:"\n"
// expected:"0s\n"
// --- FAIL: TestPrintConvertedSeconds (0.41s)
// FAIL
// FAIL	test/tests/print_converted_seconds	0.408s
// FAIL
