package bootcamp

import "github.com/alem-platform/ap"

func PrintBits(n byte) {
	for i := 0; i < 8; i++ {
		ap.PutRune(rune((n<<i)&128>>7) + '0')
	}
	ap.PutRune('\n')
}

// func main() {
// 	PrintBits(5)
// 	// 00000101
// 	PrintBits(255)
// 	// 11111111
// 	PrintBits(0)
// 	// 00000000
// }
