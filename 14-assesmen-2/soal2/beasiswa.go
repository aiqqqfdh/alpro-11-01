package main 

import "fmt"

const nMax = 100

type pelamar struct {
	nim int
	nama string
	ipk float64
}

type TabPelamar [nMax]pelamar

func sortByIPK(T *TabPelamar, n int) {
	var idx int
	var temp pelamar

	for i := 0; i < n; i++ {
		idx = i
		for j := i + 1; j < n; j++ {
			if T[i].ipk > T[idx]. ipk || (T[j].ipk == T[idx].ipk && T[j].nim < T[idx].nim) {
				idx = j
			}
		}
		temp = T[i]
		T[i] = T[idx]
		T[idx] = temp
	}
}

func cetakPeringkat(T TabPelamar, n, k int) {

	fmt.Println("Peringkat pelamar beasiswa: ")
	for i := 0; i < n; i++ {
		fmt.Println("IPK: ", i+1,". ", T[i].nim, T[i].nama, T[i].ipk)
	}

	fmt.Println("Penerima beasiswa: ")
	for j := 0; j < k && j < n; j++ {
		if j > 0 {
			fmt.Print(", ")
		}
		fmt.Print(T[j].nama)
	}
	fmt.Println()
}

func sequentialSearchNIM(T TabPelamar, n, nimCari int) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nimCari {
			return i
		}
	}
	return -1
}

func prosesQuery(T TabPelamar, n, k, q int) {
	var nimCari, idx int

	fmt.Println("Verifikasi Pendaftaran")
	for i := 0; i < q; i++ {
		fmt.Scan(&nimCari)
		idx = sequentialSearchNIM(T, n, nimCari)

		if idx == -1 {
			fmt.Print(nimCari," ", "TIDAK TERDAFTAR ")
		} else if idx < k {
			fmt.Print(T[idx].nim," ", T[idx].nama," ", "TERDAFTAR (penerima beasiswa)")
		} else {
			fmt.Print(T[idx].nim," ", T[idx].nama," ","TERDAFTAR (tidak masuk kuota)")
		}
	}
}

func main() {
	var T TabPelamar
	var n, k, q int
	var nama string

	fmt.Scan(&n, &k, &q)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nim, &nama, &T[i].ipk)
		T[i].nama = nama
	}

	sortByIPK(&T, n)
	cetakPeringkat(T, n, k)
	prosesQuery(T, n, k, q)
}