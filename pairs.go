package main

import "fmt"

func Pairs() string {

	var str = ""

	for i := 0; i < 99; i++ {

		for j := i + 1; j < 100 ; j++ {

			str += fmt.Sprintf("%02d %02d ,", i, j)
		}
	}
	str = str[:len(str)-2]
	return str
}

func main() {
	fmt.Println(Pairs())
}
