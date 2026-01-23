package main

import (
	"fmt"
)

func IntVsFloat(i int, f float32) string {

	number := float32(i)

	if number < f {
		return "Float"
	} else if number > f {
		return "Integer"
	} else {
		return "Same"
	}
}

func main() {
	fmt.Println(IntVsFloat(5, 8.8))
}
