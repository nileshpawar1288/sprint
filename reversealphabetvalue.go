package main

import "fmt"

func ReverseAlphabetValue(ch rune) rune {

	return 'a' + ('z' - ch)

}

func main() {

	fmt.Println(ReverseAlphabetValue('a'))

}
