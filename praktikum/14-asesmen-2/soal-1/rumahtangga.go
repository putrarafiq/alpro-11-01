package main

import "fmt"

const NMAX int = 1000

type barang struct {
	nama  string
	harga int
}

type tabBarang [NMAX]barang

func inputBarang(A *tabBarang, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].nama, &A[i].harga)
	}
}

func lebihKecil(a, b barang) bool {
	if len(a.nama) != len(b.nama) {
		return len(a.nama) < len(b.nama)
	}
	return a.nama < b.nama
}

func selectionSort(A *tabBarang, n int) {
	for i := 0; i < n-1; i++ {
		idx := i
		for j := i + 1; j < n; j++ {
			if lebihKecil(A[j], A[idx]) {
				idx = j
			}
		}
		A[i], A[idx] = A[idx], A[i]
	}
}

func tampilBarang(A tabBarang, n int) {
	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Println(A[i].nama, A[i].harga)
	}
}

func main() {
	var data tabBarang
	var n int
	fmt.Scan(&n)
	inputBarang(&data, n)
	selectionSort(&data, n)
	tampilBarang(data, n)
}