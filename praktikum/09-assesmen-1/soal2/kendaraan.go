package main 

import "fmt"

func main() {
	var jenis string
	m := 0
	t := 0
	k := 0


	for {
		fmt.Scan(&jenis)

		if jenis == "M" {
			m++
		} else if jenis == "T" {
			t++
		} else if jenis == "K" {
			k++
		} else {
			break
		}

	}
	fmt.Println("Tipe M = ",m)
	fmt.Println("Tipe K = ",k)
	fmt.Println("Tipe T = ",t)
}