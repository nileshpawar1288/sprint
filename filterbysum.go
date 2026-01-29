package main



func FilterBySum(arr [][]int, limit int) [][]int {

	result := [][]int{}

	for _, sub := range arr {
		sum := 0

		for _, v := range sub {
			sum += v
		}

		if sum >= limit {
			result = append(result, sub)
		}
	}
	return result

}

//func main() {
//	fmt.Println(FilterBySum([][]int{{1, 2, 3}, {2, 3, 4}, {3, 4, 5}}, 9))
// }
