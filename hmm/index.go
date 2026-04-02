package main

import (
	"fmt"
	"maps"
)

func main() {
	var eg int

	var one, two = 1, 2

	var a = "string"
	b := 1

	c := false

	d := 3e24

	stament := true && false

	stament = false

	fmt.Println("heloo")

	const con int = 1

}

func forloops() {

	n := 1

	for n <= 10 {
		fmt.Println("n ", n)
		n += 1
	}

	for i := 1; i < 10; i++ {
		fmt.Println(i)
	}

	for i := range 3 {
		fmt.Println(i)
	}

	for n := range 6 {
		if n%2 == 0 {
			continue
		}
		fmt.Println(n)
	}

}

func ifelse() {
	a := 10

	if a < 10 {
		fmt.Println("a is greater than 10")
	} else if a > 20 {
		fmt.Println("something heller")
	} else {
		fmt.Println("a is smaller that 10")
	}
}

func switchThing() {
	var n = 20

	switch n {
	case 10:
		fmt.Println(("n is 10"))
	case 12:
		fmt.Println("choco")
	}
}

func arrays() {
	var a [5]int
}

func mapsfn() {

	var a = map[string]int{"1": 1, "2": 2}
	var b = map[string]int{"1": 1, "2": 2}

	username := "from the db"

	if username == "choco" {
		a[username] = 1
	} else if username == "hello" {
		a[username] = 69
	}

	if maps.Equal(a, b) {
		fmt.Println("letssss goooo")
	}

	clear(a)
	clear(b)

	delete(a, "1")

}

func add(a int, b int) int {
	return a + b
}

func sub(a int, b int) int {
	return a - b
}

func mul(a int, b int) int {
	return a * b
}

func div(a int, b int) int {
	return a / b
}

func calculate(a int, b int) int {
	res := sub(a, b)

	return res

}

func returnVals(a int) (int, int) {
	return 2, a
}

func use() {
	a, b := returnVals(1)

	fmt.Println(a)
	fmt.Println(b)
}
