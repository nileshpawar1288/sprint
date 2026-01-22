package main

import "fmt"

func StrConcat(s1, s2, delim string) string {

	var x = s1 + delim + s2

	return x

}

func main() {

	fmt.Println(StrConcat("is", "this", "workin"))

}
