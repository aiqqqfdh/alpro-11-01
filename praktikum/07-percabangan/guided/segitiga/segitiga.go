package main 

import "fmt"

func main() {
	var x, y, z int
	fmt.Scan(&x, &y, &z)

	if x + y <= z || y + z <= x || x + z <= y {
		fmt.Print("bukan segitiga")
	} else if x == y && y == z {
		fmt.Print("segitiga sama sisi")
	} else if x == y || y == z  || x == z{
		fmt.Print("segitiga sama kaki")
	} else if x != y && y != z  && x != z {
		fmt.Print("segitiga sembarang")
	}

}