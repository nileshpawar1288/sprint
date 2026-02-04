package main

//import "fmt"

func ToCapitalCase(s string) string {
	result := ""
	inWord := false

	for _, ch := range s {

		// check if alphanumeric
		if (ch >= 'a' && ch <= 'z') ||
			(ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') {

			// start of new word
			if !inWord {
				if ch >= 'a' && ch <= 'z' {
					ch = ch - ('a' - 'A') // make uppercase
				}
				result += string(ch)
				inWord = true
			} else {
				// inside word → lowercase
				if ch >= 'A' && ch <= 'Z' {
					ch = ch + ('a' - 'A')
				}
				result += string(ch)
			}

		} else {
			// non-alphanumeric breaks the word
			inWord = false
			result += string(ch)
		}
	}

	return result
}

//func main() {
//	fmt.Println(ToCapitalCase("hello! great to see you! how-are-you-doing-2day?"))
//}
