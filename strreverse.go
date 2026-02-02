package main

//import (
//	"fmt"
//)

func StrReverse(s string) string {

	result := ""

	for _, v := range s {
		result = string(v) + result
	}
	return result

}

//func main() {

//	str := "Hello Coder!"
//	strRev := StrReverse(str)

//	fmt.Println(str)
//	fmt.Println(strRev)

//}
