package main 

import "fmt"

const NMAX = 1000

type TabArray [NMAX]int

func cariModus(A TabArray, n int) {
	var modus, maks, muncul int

	maks = 0

	for i := 0; i < n; i++ {
		muncul = 0
		for j := 0; j < n; j++ {
			if A[i] == A[j] {
				muncul++
			}
		}

		if muncul > maks {
			maks = muncul
			modus = A[i]
		}
	}

	if maks <= 1 {
		fmt.Println("array bilangan tidak memiliki modus")
	} else {
		fmt.Println("Modus: ", modus)
		fmt.Print("Frekuensi kemunculan: ", maks)
	}
}

func main() {
	var A TabArray
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	cariModus(A, n)
}