package main


func AlphabetMastery(n int) string {

	result := ""

	//var n int = i

	for i := 97; i < 97+n; i++ {

		result += string(rune(i))
	}

	return result
}
