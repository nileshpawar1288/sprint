package main


func Doop(a int, op string, b int) int {

	switch op {
	case "+":
		return (a + b)
	case "-":
		return (a - b)
	case "/":
		return (a / b)
		if a == 0 {
			return 0
		} else {
			return a / b
		}
	case "*":
		return (a * b)
	case "%":
		return (a % b)
		if a == 0 {
			return 0
		} else {
			return a % b
		}
		default: return 0
	}


}

func main() {
	fmt.Println(Doop(5, "%", 5))
}
