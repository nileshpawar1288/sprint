package main

import "fmt"

func GenerateRange(min, max int) []int {

	if min >= max {

		return nil
		//If min is greater than or equal to max, the function should return a nil slice
	}
	length := max - min
	numbers := make([]int, length)

	//The function should return a slice of integers containing all values between min (inclusive) and max (exclusive) using the make function to create the slice.

	//for loop for to meet the conditions

	for i := 0; i < length; i++ {
		numbers[i] = min + i
	}
	return numbers
}
