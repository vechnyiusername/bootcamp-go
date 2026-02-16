package bootcamp

// import "fmt"

func ToUpper2(s string) string {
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

func TextToMorse(s string) string {
	// Create a map for Morse code
	s = ToUpper2(s)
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
	for i := 0; i < len(s); i++ {
		for k, v := range morseCode {
			if string(k) == string(s[i]) {
				str += v + " "
			}
		}
	}
	if len(str) > 0 {
		str = str[:len(str)-1]
	}
	return str
}

// func main() {
// 	fmt.Println(TextToMorse("SOS"))                 // ... --- ...
// 	fmt.Println(TextToMorse("salem, how are you?")) // ... .- .-.. . -- --..-- .... --- .-- .- .-. . -.-- --- ..- ..--..
// }
