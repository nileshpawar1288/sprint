package main

import "fmt"

func ReverseAlphabetValue(ch rune) rune {

	return rune(122 - (int(ch) - 97))

}

func main() {
	fmt.Println(ReverseAlphabetValue('b'))

}
