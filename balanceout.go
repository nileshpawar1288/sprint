package main

//import "fmt"

func BalanceOut(arr []bool) []bool {

	truecount := 0
	falsecount := 0

	for _, v := range arr {
		if v {
			truecount++
		} else {
			falsecount++
		}
	}
	// blalance array

	if truecount > falsecount {
		diff := truecount - falsecount
		for i := 0; i < diff; i++ {
			arr = append(arr, false)
		}
	} else if falsecount > truecount {
		diff := falsecount - truecount
		for i := 0; i < diff; i++ {
			arr = append(arr, true)
		}
	}
	return arr
}
//func main() 
	//fmt.Println(BalanceOut([]bool{true, false, false, false}))

