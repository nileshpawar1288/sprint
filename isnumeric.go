package main

//import "fmt"

func IsNumeric(s string) bool {

	if s == "" {
		return false // Or true, depending on requirements for empty strings
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
