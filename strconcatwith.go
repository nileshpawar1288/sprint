package main

//import "fmt"

func StrConcatWith(strs []string, sep string) string {

var new string


for i := range strs {
   new += strs[1] + sep
   }
 return new[:len(new)-len(sep)]

}
