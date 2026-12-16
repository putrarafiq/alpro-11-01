package main

import "fmt"

const NMAX int = 50

type pengajuan struct {
	idAjuan   int
	organisasi string
	kapasitas int
	status    string
}

type tabPengajuan [NMAX]pengajuan

func sortByID(T *tabPengajuan, n int) {
	for i := 0; i < n-1; i++ {
		idx := i
		for j := i + 1; j < n; j++ {
			if T[j].idAjuan < T[idx].idAjuan {
				idx = j
			}
		}
		T[i], T[idx] = T[idx], T[i]
	}
}

func cetakDaftar(T tabPengajuan, n int) {
	fmt.Println("Daftar Pengajuan")
	for i := 0; i < n; i++ {
		fmt.Printf("%d %s %d orang - %s\n", T[i].idAjuan, T[i].organisasi, T[i].kapasitas, T[i].status)
	}
}

func binarySearchID(T tabPengajuan, n, idCari int) int {
	kiri := 0
	kanan := n - 1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].idAjuan == idCari {
			return tengah
		} else if T[tengah].idAjuan < idCari {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func prosesQuery(T tabPengajuan, n, q int) {
	var id, idx int
	fmt.Println("Hasil Pencarian")
	for i := 0; i < q; i++ {
		fmt.Scan(&id)
		idx = binarySearchID(T, n, id)
		if idx == -1 {
			fmt.Printf("%d: ID pengajuan tidak ditemukan\n", id)
		} else {
			fmt.Printf("%d %s: Kap.%d - %s\n", T[idx].idAjuan, T[idx].organisasi, T[idx].kapasitas, T[idx].status)
		}
	}
}

func main() {
	var data tabPengajuan
	var n, q int
	fmt.Scan(&n, &q)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].idAjuan, &data[i].organisasi, &data[i].kapasitas, &data[i].status)
	}
	sortByID(&data, n)
	cetakDaftar(data, n)
	prosesQuery(data, n, q)
}	