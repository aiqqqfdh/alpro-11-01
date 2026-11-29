package main

import "fmt"

func main() {
	var n int
	var daun int
	var kecil int
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&daun)
		if i == 0 || kecil > daun {
			kecil = daun
		}
	}
	fmt.Print(kecil)
}