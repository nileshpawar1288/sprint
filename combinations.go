package main

import "fmt"


func main() {


    i := 0
    j := 0
    k := 0

	for i := 0; i < 8; i++ {
		for j := i + 1; j < 9; j++ {
			for k := j + 1; k < 10; k++ {
				fmt.Printf("%d%d%d, ", i, j, k)
			}
		}
	}
	fmt.Println("")
}
