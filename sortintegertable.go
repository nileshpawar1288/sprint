package main

import (
	"fmt"
)

func SortIntegerTable(table []int) []int {

	swapped := true
	for swapped {
		swapped = false
		for i := 1; i < len(table); i++ {
			if table[i-1] > table[i] {
				table[i], table[i-1] = table[i-1], table[i]
				swapped = true
			}
		}
	}
	return table
}

//func main() {
//	fmt.Println(SortIntegerTable([]int{2, 0, 5, 4, 1, 3}))
//}
