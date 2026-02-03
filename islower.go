package main

//import (
//	"fmt"
//	"unicode"
//)

func IsLower(s string) bool {

	if s == "" {
		return false // Or true, depending on requirements for empty strings
	}
	for _, r := range s {
		if !unicode.IsLower(r) {
			return false
		}
	}
	return true
}

//func main() {
//	fmt.Println(IsLower("hello")) // true

//}
