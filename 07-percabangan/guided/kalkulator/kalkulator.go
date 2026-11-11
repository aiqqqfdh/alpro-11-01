package main

import (
	"fmt" 
)

func main() {
	var a, b int
	var op string
	fmt.Scan(&a, &op, &b)

	switch op {
	case "+":
		fmt.Print(a+b)
	case "-":
		fmt.Print(a-b)
	case "/":
		if b == 0 {
			fmt.Print("error")
		} else {
		fmt.Print(float64(a) / float64(b))
		}
	case "*":
		fmt.Print(a*b)
	case "%":
		if b == 0 {
			fmt.Print("error")
		} else {
		fmt.Print(a % b)
		}
	default:
		fmt.Print("tidak terdifinisi")
	}

}