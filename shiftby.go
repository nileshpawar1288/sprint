package main

func ShiftBy(r rune, step int) rune {

	var c rune

	c = r + rune(step)

	for c > 'z' {

		c = c - 26
	}
	return c
}

func main() {

	println(string(ShiftBy('a', 4)))

}
