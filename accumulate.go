package main

import "fmt"

func Accumulate(n int) int {
	sum := 0
	if n >= 0 {

		for i := 1; i <= n; i++ {
			sum += i
		}

	}
	return sum
}
