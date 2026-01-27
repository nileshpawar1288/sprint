package main

import "fmt"

func Countdown(n int) string {
	result := ""                                  //empty string

	for i := n; i > 0; i -= 2 {                   // countdown by 2
		result += string(rune(i)+'0') + ", "
	}

                                                	// add final part
	result += "0!"
	return result
}
