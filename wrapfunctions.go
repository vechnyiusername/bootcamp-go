package bootcamp

import "github.com/alem-platform/ap"

// package main

// import (
// 	"fmt"

// 	"github.com/alem-platform/ap"
// )

func WrapperPrintStr(fn func(str *string)) func(str *string) {
	call := func(str *string) {
		for _, i := range *str {
			ap.PutRune(i)
		}
		ap.PutRune('\n')
	}
	return call
}

func WrapperRot1(fn func(str *string)) func(str *string) {
	call := func(str *string) {
		result := ""
		for _, char := range *str {
			var shifted rune
			if char >= 'a' && char <= 'z' {
				shifted = 'a' + (char-'a'+1)%26
			} else if char >= 'A' && char <= 'Z' {
				shifted = 'A' + (char-'A'+1)%26
			} else {
				shifted = char // Non-alphabetic characters remain unchanged
			}
			result += string(shifted)
		}
		*str = result
	}
	return call
}

func WrapperRot13(fn func(str *string)) func(str *string) {
	call := func(str *string) {
		result := ""
		for _, char := range *str {
			var shifted rune
			if char >= 'a' && char <= 'z' {
				shifted = 'a' + (char-'a'+13)%26
			} else if char >= 'A' && char <= 'Z' {
				shifted = 'A' + (char-'A'+13)%26
			} else {
				shifted = char // Non-alphabetic characters remain unchanged
			}
			result += string(shifted)
		}
		*str = result
	}
	return call
}

func WrapperReverseStr(fn func(str *string)) func(str *string) {
	call := func(str *string) {
		runes := []rune(*str)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		*str = string(runes)
	}
	return call
}

func WrapFunctions(decs []func(fn func(str *string)) func(str *string)) func(str *string) {
	mockFn := func(str *string) {
		return
	}

	call := func(str *string) {
		for i := len(decs) - 1; i >= 0; i-- {
			fncal := decs[i](mockFn)
			fncal(str)
		}
	}
	return call
}

// func main() {
// 	mockFn := func(str *string) {
// 		return
// 	}

// 	fnPrint := WrapperPrintStr(mockFn)

// 	str := "salem?"
// 	fnPrint(&str) // salem?

// 	fnRot1 := WrapperRot1(mockFn)
// 	fnRot1(&str)
// 	fnPrint(&str) // tbmfn?

// 	fnRot13 := WrapperRot13(mockFn)
// 	fnRot13(&str)
// 	fnPrint(&str) // gozsa?

// 	fnReverse := WrapperReverseStr(mockFn)
// 	fnReverse(&str)
// 	fnPrint(&str) // ?aszog

// 	fmt.Println("United Func Results")
// 	wrappedFns := WrapFunctions([]func(fn func(str *string)) func(str *string){
// 		WrapperPrintStr,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperRot1,
// 		WrapperPrintStr,
// 		WrapperReverseStr,
// 		WrapperPrintStr,
// 	})
// 	wrappedFns(&str)
// 	// ?aszog
// 	// gozsa?
// 	// salem?
// }
