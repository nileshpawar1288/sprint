package main

//import "fmt"

func IsLower(s string) bool {

	if s == "" {
		return false // Or true, depending on requirements for empty strings
	}
	for _, r := range s {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}

//func main() {
//	fmt.Println(IsLower("hello"))

//}

