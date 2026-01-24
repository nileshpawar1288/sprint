package main


func Doop(a int, op string, b int) int {

	switch op {
	case "+":
		return (a + b)
	case "-":
		return (a - b)
	case "/":
		if a == 0 {
			return 0
		} else {
			return a / b
		}
	case "*":
		return (a * b)
	case "%":
		if a == 0 {
			return 0
		} else {
			return a % b
		}
		default: return 0
	}


}


func main() {
	Print(Doop(5, "%", 5))
}
