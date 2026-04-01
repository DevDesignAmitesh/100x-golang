package main

import "fmt"

func main() {

	// var a [5]int

	// fmt.Println(a)

	// a[2] = 10
	// fmt.Println(a)
	// fmt.Println(len(a))

	// b := [5]int{1, 2, 3, 4, 5}
	// fmt.Println(b)

	// b = [...]int{1, 2, 3, 4, 5}
	// fmt.Println(b)

	// b = [...]int{100, 2: 50, 3: 400, 500}
	// fmt.Println(b)

	var twoD [2][3]string

	// for i := range 2 {
	// 	for j := range 3 {
	// 		twoD[i][j] = i + j
	// 	}
	// }

	twoD = [2][3]string{
		{"faaa", "helo"},
		{"faa", "faa"},
	}
	fmt.Println("2d: ", twoD)
}
