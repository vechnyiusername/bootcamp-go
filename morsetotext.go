package bootcamp

// import "fmt"

func ToUpper3(s string) string {
	var result string
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			result += string(r - 32)
		} else {
			result += string(r)
		}
	}
	return result
}

func MorseToText(s string) string {
	var spaceMorse []string

	// Create a map for Morse code
	spaceMorse = Split2(s, " ")

	str := ""
	morseCode := map[rune]string{
		'A': ".-", 'B': "-...", 'C': "-.-.", 'D': "-..", 'E': ".",
		'F': "..-.", 'G': "--.", 'H': "....", 'I': "..", 'J': ".---",
		'K': "-.-", 'L': ".-..", 'M': "--", 'N': "-.", 'O': "---",
		'P': ".--.", 'Q': "--.-", 'R': ".-.", 'S': "...", 'T': "-",
		'U': "..-", 'V': "...-", 'W': ".--", 'X': "-..-", 'Y': "-.--",
		'Z': "--..", '1': ".----", '2': "..---", '3': "...--", '4': "....-",
		'5': ".....", '6': "-....", '7': "--...", '8': "---..", '9': "----.",
		'0': "-----", '.': ".-.-.-", ',': "--..--", '?': "..--..",
	}
	for i := 0; i < len(spaceMorse); i++ {
		for k, v := range morseCode {
			if string(v) == string(spaceMorse[i]) {
				str += string(k)
			}
			k = k
		}
	}

	return ToUpper3((str))
}

// func main() {
// 	fmt.Println(MorseToText("... --- ..."))                                                       // SOS
// 	fmt.Println(MorseToText("... .- .-.. . -- --..-- .... --- .-- .- .-. . -.-- --- ..- ..--..")) // SALEM,HOWAREYOU?
// }

func Split2(s string, sep string) []string {
	var result []string
	if sep == "" {
		for _, char := range s {
			result = append(result, string(char))
		}
		return result
	}

	start := 0
	for {
		index := indexOf22(s, sep, start)
		if index == -1 {
			break
		}
		result = append(result, s[start:index])
		start = index + len(sep)
	}
	result = append(result, s[start:])

	return result
}

func indexOf22(s, sep string, start int) int {
	if sep == "" {
		return -1
	}
	for i := start; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			return i
		}
	}
	return -1
}
