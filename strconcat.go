package main



func StrConcat(s1, s2, delim string) string {

	var x = s1 + delim + s2

	return x

}

func main() {

	println(StrConcat("is", "this", "workin"))

}
