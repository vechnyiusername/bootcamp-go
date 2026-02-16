package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Print("Enter text: ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n') // Read until a newline character

	charCount := len(input) - 1
	sentenceCount := countSentences(input)
	wordCount := countWords(input)
	lettersCount, digitsCount, vowelsCount, consonantsCount := countLettersDigits(input)
	spacesCount := countSpaces(input)
	specialCount := charCount - (lettersCount + digitsCount + spacesCount)

	// Print statistics

	fmt.Printf("Characters: %d\n", charCount)
	fmt.Printf("Sentences: %d\n", sentenceCount)
	fmt.Printf("Words: %d\n", wordCount)
	fmt.Printf("Letters: %d\n", lettersCount)
	fmt.Printf("Vowels: %d\n", vowelsCount)
	fmt.Printf("Consonants: %d\n", consonantsCount)
	fmt.Printf("Digits: %d\n", digitsCount)
	fmt.Printf("Spaces: %d\n", spacesCount)
	fmt.Printf("Special Characters: %d\n", specialCount)
}

func countSentences(text string) int {
	sentences := 0
	inSentence := false

	for i := 0; i < len(text)-1; i++ {
		if text[i] == '.' || text[i] == '!' || text[i] == '?' {
			if inSentence {
				sentences++
				inSentence = false
			}
		} else if text[i] != ' ' && text[i] != '\n' {
			inSentence = true
		}
	}
	if inSentence {
		sentences++ // Count the last sentence if it's valid
	}

	return sentences
}

func countWords(text string) int {
	wordCount := 0
	inWord := false

	for i := 0; i < len(text)-1; i++ {
		if isLetter(text[i]) {
			if !inWord {
				wordCount++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	return wordCount
}

func countLettersDigits(text string) (letters, digits, vowels, consonants int) {
	for i := 0; i < len(text)-1; i++ {
		if isLetter(text[i]) {
			letters++
			if isVowel(text[i]) {
				vowels++
			} else {
				consonants++
			}
		} else if isDigit(text[i]) {
			digits++
		}
	}
	return
}

func countSpaces(text string) int {
	spaces := 0
	for i := 0; i < len(text)-1; i++ {
		if text[i] == ' ' {
			spaces++
		}
	}
	return spaces
}

func isLetter(r byte) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isVowel(r byte) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func isDigit(r byte) bool {
	return r >= '0' && r <= '9'
}

// input:"Hello world. How are you today? I hope fine!\n"
// actual:"Enter text: \nCharacters: 5\nSentences: 1\nWords: 1\nLetters: 5\nVowels: 2\nConsonants: 3\nDigits: 0\nSpaces: 0\nSpecial Characters: 0\n"
// expected:"Enter text: Characters: 44\nSentences: 3\nWords: 9\nLetters: 33\nVowels: 15\nConsonants: 18\nDigits: 0\nSpaces: 8\nSpecial Characters: 3\n"

// input:"3 iqO59lC[Z^L JRB}ywx0C-}0* + ?)W2R4 j >Z~p Z@4?Xb9`f@uN22\n"
// actual:"Enter text: Characters: 58\nSentences: 3\nWords: 16\nLetters: 25\nVowels: 3\nConsonants: 22\nDigits: 11\nSpaces: 7\nSpecial Characters: 15\n"
// expect:"Enter text: Characters: 58\nSentences: 3\nWords: 13\nLetters: 25\nVowels: 3\nConsonants: 22\nDigits: 11\nSpaces: 7\nSpecial Characters: 15\n"
