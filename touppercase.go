package main

//import (
//	"fmt"
//)

                                                     // ToUpperCase converts all lowercase ASCII letters to uppercase
func ToUpperCase(s string) string {
	runes := []rune(s)
	for i, r := range runes {
		                                    // Check if character is lowercase ASCII
		if r >= 'a' && r <= 'z' {
			                            // Convert to uppercase by subtracting 32
			runes[i] = r - 32
		}
	}
	return string(runes)
}

//func main() {
//	fmt.Println(ToUpperCase("Hello! How's your day going?")) // HELLO! HOW'S YOUR DAY GOING?
//}
