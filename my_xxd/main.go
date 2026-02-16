package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func main() {
	if len(os.Args) != 2 && len(os.Args) != 4 {
		PrintLn("usage: my_xxd [-c number] file")
		return
	}
	number := 16
	_ = number
	for _, arg := range os.Args[1:] {
		if arg == "-c" {
			if len(os.Args) != 4 {
				PrintLn("usage: my_xxd [-c number] file")
				return
			}
			if !IsNumeric(os.Args[2]) {
				PrintLn("usage: my_xxd [-c number] file")
				return
			} else {
				number = Atoi(os.Args[2])
			}
		}
	}

	file := os.Args[len(os.Args)-1]
	data, err := os.ReadFile(file)
	_ = data
	if err != nil {
		PrintLn("my_xxd: " + file + ": No such file or directory")
		return
	}
	newData := SplitToLen(string(data), number)
	for k, l := range newData {
		_ = l
		Print("000000" + ConvertHex(k*number) + ": ")
		for i, c := range l {
			if i != 0 && i%2 == 0 {
				Print(" ")
			}
			Print(ConvertHex(int(c)))
		}
		if k == len(newData)-1 {
			size := (number-len(l))*2 + (number-len(l))/2
			if len(l)%2 == 0 {
				size = (number-len(l))*2 + (number-len(l)+1)/2
			}
			for i := 0; i < size; i++ {
				ap.PutRune(' ')
			}
		}
		PrintLn("  " + Replace(l, "\n", "."))
	}
}

func SplitToLen(s string, base int) []string {
	result := []string{}
	i := 0
	for i < len(s) {
		if len(s) <= base {
			break
		}
		if i%base == 0 && i != 0 {
			result = append(result, s[:base])
			s = s[base:]
			i -= base
		}
		i++
	}
	result = append(result, s)
	return result
}

func Replace(s string, old string, new string) string {
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			s = s[:i] + new + s[i+len(old):]
			i += len(old)
		}
	}
	return s
}

func ConvertHex(num int) string {
	runes := []rune("0123456789abcdef")

	if num == 0 {
		return "00"
	}

	var hex string
	for num > 0 {
		remainder := num % 16
		hex = string(runes[remainder]) + hex
		num = num / 16
	}

	if len(hex) == 1 {
		hex = "0" + hex
	}

	return hex
}

func Print(s string) {
	for _, c := range s {
		ap.PutRune(c)
	}
}

func PrintLn(s string) {
	if len(s) < 1 {
		Print("\n")
		return
	}
	if s[len(s)-1] != '\n' {
		s = s[:] + "\n"
	}
	Print(s)
}

func Itoa(n int) string {
	s := ""
	if n < 0 {
		n *= -1
		s = "-"
	}
	if n < 10 {
		s = s[:] + string(rune(n+'0'))
		return s
	}
	s = s[:] + Itoa(n/10) + string(rune(n%10+'0'))
	return s
}

func Atoi(s string) int {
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

func IsNumeric(s string) bool {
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

func Split(s string, sep string) []string {
	var result []string

	var i int = 0
	for i+len(sep) < len(s) {
		if s[i:i+len(sep)] == sep {
			if len(sep) == 0 {
				result = append(result, s[:i+1])
				s = s[i+1:]
			} else {
				result = append(result, s[:i])
				s = s[i+len(sep):]
			}
			i = 0
			continue
		}
		i++
	}
	if len(s[:]) > 0 {
		result = append(result, s[:])
	}
	if len(result) == 0 {
		result = append(result, "")
	}
	return result
}

/*

input:[]string{"lDSJ.txt"}
actual:		"
00000000: 2062 726f 776e 2067 7265 6174 2077 6974   brown great wit
00000010: 680a                                      h."
expected:	"
00000000: 2062 726f 776e 2067 7265 6174 2077 6974   brown great wit
00000010: 680a                                     h."


input:[]string{"-c", "4", "e.txt"}
actual:
"
00000000: 206c 6f6f   loo
00000004: 6b69 6e67  king
00000008: 206c 6f6f   loo
0000000c: 6b69 6e67  king
00000010: 206f 7665   ove
00000014: 7220 6c61  r la
00000018: 7a79 2061  zy a
"
"
00000000: 206c 6f6f   loo
00000004: 6b69 6e67  king
00000008: 206c 6f6f   loo
0000000c: 6b69 6e67  king
00000010: 206f 7665   ove
00000014: 7220 6c61  r la
00000018: 7a79 2061  zy a
0000001c: 0a         .
"
input:[]string{"-c", "4", "L8ij.txt"}
actual:		"00000000: 206f 7665   ove\n00000004: 7220 610a  r a.\n00000008: 2066 6f72   for\n0000000c: 2066 6f72   for\n00000010: 2074 6865   the\n00000014: 2061 2071   a q\n00000018: 7569 636b  uick\n0000001c: 0a20 646f  . do\n00000020: 6720 7468  g th\n00000024: 6520 6a75  e ju\n00000028: 6d70 7320  mps \n0000002c: 6120 6c61  a la\n00000030: 7a79 0a20  zy. \n00000034: 6c61 7a79  lazy\n00000038: 206c 6f6f   loo\n0000003c: 6b69 6e67  king\n00000040: 2066 6f72   for\n00000044: 2064 6f67   dog\n"
expected:	"00000000: 206f 7665   ove\n00000004: 7220 610a  r a.\n00000008: 2066 6f72   for\n0000000c: 2066 6f72   for\n00000010: 2074 6865   the\n00000014: 2061 2071   a q\n00000018: 7569 636b  uick\n0000001c: 0a20 646f  . do\n00000020: 6720 7468  g th\n00000024: 6520 6a75  e ju\n00000028: 6d70 7320  mps \n0000002c: 6120 6c61  a la\n00000030: 7a79 0a20  zy. \n00000034: 6c61 7a79  lazy\n00000038: 206c 6f6f   loo\n0000003c: 6b69 6e67  king\n00000040: 2066 6f72   for\n00000044: 2064 6f67   dog\n00000048: 0a         .\n"

/app
=== RUN   TestMyXxd
input:[]string{"-c", "2", "67.txt"}
actual:		"00000000: 2061   a\n00000002: 6476  dv\n00000004: 656e  en\n00000006: 7475  tu\n00000008: 7265  re\n0000000a: 7320  s \n0000000c: 6a75  ju\n0000000e: 6d70  mp\n00000010: 7320  s \n00000012: 6a75  ju\n00000014: 6d70  mp\n00000016: 7320  s \n00000018: 7375  su\n0000001a: 6e6e  nn\n0000001c: 790a  y.\n0000001e: 2074   t\n00000020: 6865  he\n00000022: 2077   w\n00000024: 6974  it\n00000026: 6820  h \n00000028: 6120  a \n0000002a: 666f  fo\n0000002c: 780a  x.\n0000002e: 2069   i\n00000030: 6e20  n \n00000032: 6f76  ov\n00000034: 6572  er\n00000036: 0a20  . \n00000038: 7175  qu\n0000003a: 6963  ic\n0000003c: 6b20  k \n0000003e: 6164  ad\n00000040: 7665  ve\n00000042: 6e74  nt\n00000044: 7572  ur\n00000046: 6573  es\n00000048: 2062   b\n0000004a: 726f  ro\n0000004c: 776e  wn\n0000004e: 2066   f\n00000050: 6f72  or\n00000052: 0a20  . \n00000054: 6120  a \n00000056: 6f76  ov\n00000058: 6572  er\n0000005a: 2066   f\n0000005c: 6f72  or\n0000005e: 206c   l\n00000060: 6f6f  oo\n00000062: 6b69  ki\n00000064: 6e67  ng\n"
expected:	"00000000: 2061   a\n00000002: 6476  dv\n00000004: 656e  en\n00000006: 7475  tu\n00000008: 7265  re\n0000000a: 7320  s \n0000000c: 6a75  ju\n0000000e: 6d70  mp\n00000010: 7320  s \n00000012: 6a75  ju\n00000014: 6d70  mp\n00000016: 7320  s \n00000018: 7375  su\n0000001a: 6e6e  nn\n0000001c: 790a  y.\n0000001e: 2074   t\n00000020: 6865  he\n00000022: 2077   w\n00000024: 6974  it\n00000026: 6820  h \n00000028: 6120  a \n0000002a: 666f  fo\n0000002c: 780a  x.\n0000002e: 2069   i\n00000030: 6e20  n \n00000032: 6f76  ov\n00000034: 6572  er\n00000036: 0a20  . \n00000038: 7175  qu\n0000003a: 6963  ic\n0000003c: 6b20  k \n0000003e: 6164  ad\n00000040: 7665  ve\n00000042: 6e74  nt\n00000044: 7572  ur\n00000046: 6573  es\n00000048: 2062   b\n0000004a: 726f  ro\n0000004c: 776e  wn\n0000004e: 2066   f\n00000050: 6f72  or\n00000052: 0a20  . \n00000054: 6120  a \n00000056: 6f76  ov\n00000058: 6572  er\n0000005a: 2066   f\n0000005c: 6f72  or\n0000005
*/
