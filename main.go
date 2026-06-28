package main
import "fmt"

const nmax = 100

type obat struct {
	id int
	nama string
	kategori string
	gejala string
	stok int
	exp string
}

type arr [nmax]obat

var dataObat arr
var jumData int

func main() {
	var x int

	x = -1

	for x != 0 {

		fmt.Println("===== APOTEK SMART =====")
		fmt.Println("1. Tambah Obat")
		fmt.Println("2. Tampilkan Obat")
		fmt.Println("3. Ubah Obat")
		fmt.Println("4. Hapus Obat")
		fmt.Println("5. Cari Obat Sequential Search")
		fmt.Println("6. Cari Obat Binary Search")
		fmt.Println("7. Urutkan Selection Sort")
		fmt.Println("8. Urutkan Insertion Sort")
		fmt.Println("9. Statistik Obat")
		fmt.Println("0. Keluar")

		fmt.Println("")
		fmt.Print("Pilih Angka Untuk Memilih Menu: ")
		fmt.Scan(&x)

		if x == 1 {
			tambahObat(&dataObat, &jumData)
		} else if x == 2 {
			tampilObat(dataObat, jumData)
		} else if x == 3 {
			ubahObat(&dataObat, jumData)
		} else if x == 4 {
			hapusObat(&dataObat, &jumData)
		} else if x == 5 {
			sequentialSearch(dataObat, jumData)
		} else if x == 6 {
			binarySearch(&dataObat, jumData)
		} else if x == 7 {
			selectionSort(&dataObat, jumData)
		} else if x == 8 {
			insertionSort(&dataObat, jumData)
		} else if x == 9 {
			statistikObat(dataObat, jumData)
		} else if x == 0 {
			fmt.Println("Program selesai.")
		} else {
			fmt.Println("Menu tidak tersedia.")
		}

		fmt.Println("")
	}
}

func tambahObat(A *arr, n *int) {

	if *n < nmax {

		fmt.Println("ID : ")
		fmt.Scan(&A[*n].id)

		fmt.Println("Nama Obat : ")
		fmt.Scan(&A[*n].nama)

		fmt.Println("Kategori : ")
		fmt.Scan(&A[*n].kategori)

		fmt.Println("Gejala : ")
		fmt.Scan(&A[*n].gejala)

		fmt.Println("Jumlah Stok : ")
		fmt.Scan(&A[*n].stok)

		fmt.Println("Tanggal Expired : ")
		fmt.Scan(&A[*n].exp)

		*n++

		fmt.Println("Data obat berhasil ditambahkan.")

	} else {

		fmt.Println("Data obat sudah penuh.")
	}
}

func tampilObat(A arr, n int) {

	if n == 0 {

		fmt.Println("Belum ada data obat.")

	} else {

		for i := 0; i < n; i++ {

			fmt.Println("Data Obat ke-", i+1)
			fmt.Println("ID       :", A[i].id)
			fmt.Println("Nama     :", A[i].nama)
			fmt.Println("Kategori :", A[i].kategori)
			fmt.Println("Gejala   :", A[i].gejala)
			fmt.Println("Stok     :", A[i].stok)
			fmt.Println("Expired  :", A[i].exp)
			fmt.Println("")
		}
	}
}

func ubahObat(A *arr, n int) {
	var idUbah int
	var idx int
	var ketemu bool

	fmt.Print("Masukkan ID obat yang ingin diubah: ")
	fmt.Scan(&idUbah)

	for i := 0; i < n; i++ {

		if A[i].id == idUbah {

			idx = i
			ketemu = true
		}
	}

	if ketemu == false {

		fmt.Println("Data obat tidak ditemukan.")

	} else {

		fmt.Println("Nama Obat : ")
		fmt.Scan(&A[idx].nama)

		fmt.Println("Kategori : ")
		fmt.Scan(&A[idx].kategori)

		fmt.Println("Gejala : ")
		fmt.Scan(&A[idx].gejala)

		fmt.Println("Jumlah Stok : ")
		fmt.Scan(&A[idx].stok)

		fmt.Println("Tanggal Expired : ")
		fmt.Scan(&A[idx].exp)

		fmt.Println("Data obat berhasil diubah.")
	}
}

func hapusObat(A *arr, n *int) {
	var idHapus int
	var idx int
	var ketemu bool

	fmt.Print("Masukkan ID obat yang ingin dihapus: ")
	fmt.Scan(&idHapus)

	for i := 0; i < *n; i++ {

		if A[i].id == idHapus {

			idx = i
			ketemu = true
		}
	}

	if ketemu == false {

		fmt.Println("Data obat tidak ditemukan.")

	} else {

		for i := idx; i < *n-1; i++ {

			A[i] = A[i+1]
		}

		*n--

		fmt.Println("Data obat berhasil dihapus.")
	}
}

func sequentialSearch(A arr, n int) {
	var cari string
	var ketemu bool

	fmt.Print("Masukkan nama obat atau gejala: ")
	fmt.Scan(&cari)

	for i := 0; i < n; i++ {

		if A[i].nama == cari || A[i].gejala == cari {

			ketemu = true

			fmt.Println("Data ditemukan:")
			fmt.Println("ID      :", A[i].id)
			fmt.Println("Nama    :", A[i].nama)
			fmt.Println("Kategori:", A[i].kategori)
			fmt.Println("Gejala  :", A[i].gejala)
			fmt.Println("Stok    :", A[i].stok)
			fmt.Println("Exp     :", A[i].exp)
			fmt.Println("")
		}
	}

	if ketemu == false {
		fmt.Println("Data tidak ditemukan.")
	}
}

func binarySearch(A *arr, n int) {
	var cari string
	var kiri, kanan, tengah int
	var ketemu bool

	sortNama(A, n)

	fmt.Print("Masukkan nama obat: ")
	fmt.Scan(&cari)

	kiri = 0
	kanan = n - 1

	for kiri <= kanan && ketemu == false {

		tengah = (kiri + kanan) / 2

		if A[tengah].nama == cari {

			ketemu = true

		} else if cari < A[tengah].nama {

			kanan = tengah - 1

		} else {

			kiri = tengah + 1
		}
	}

	if ketemu == true {

		fmt.Println("Data ditemukan:")
		fmt.Println("ID      :", A[tengah].id)
		fmt.Println("Nama    :", A[tengah].nama)
		fmt.Println("Kategori:", A[tengah].kategori)
		fmt.Println("Gejala  :", A[tengah].gejala)
		fmt.Println("Stok    :", A[tengah].stok)
		fmt.Println("Exp     :", A[tengah].exp)

	} else {

		fmt.Println("Data tidak ditemukan.")
	}
}

func sortNama(A *arr, n int) {
	var temp obat
	var j int

	for i := 1; i < n; i++ {

		temp = A[i]
		j = i - 1

		for j >= 0 && A[j].nama > temp.nama {

			A[j+1] = A[j]
			j--
		}

		A[j+1] = temp
	}
}

func selectionSort(A *arr, n int) {
	var idxMin int
	var temp obat

	for i := 0; i < n-1; i++ {

		idxMin = i

		for j := i + 1; j < n; j++ {

			if A[j].exp < A[idxMin].exp {

				idxMin = j
			}
		}

		temp = A[i]
		A[i] = A[idxMin]
		A[idxMin] = temp
	}

	fmt.Println("Data berhasil diurutkan menggunakan Selection Sort.")
}

func insertionSort(A *arr, n int) {
	var temp obat
	var j int

	for i := 1; i < n; i++ {

		temp = A[i]
		j = i - 1

		for j >= 0 && A[j].exp < temp.exp {

			A[j+1] = A[j]
			j--
		}

		A[j+1] = temp
	}

	fmt.Println("Data berhasil diurutkan menggunakan Insertion Sort.")
}

func statistikObat(A arr, n int) {
	var batasExp string
	var jumlahHampirHabis int
	var jumlahAkanExpired int

	fmt.Println("Masukkan batas tanggal expired : ")
	fmt.Scan(&batasExp)

	fmt.Println("Obat yang hampir habis:")

	for i := 0; i < n; i++ {

		if A[i].stok <= 5 {

			jumlahHampirHabis++

			fmt.Println("Nama :", A[i].nama)
			fmt.Println("Stok :", A[i].stok)
			fmt.Println("")
		}
	}

	fmt.Println("Obat yang akan segera kadaluarsa:")

	for i := 0; i < n; i++ {

		if A[i].exp <= batasExp {

			jumlahAkanExpired++

			fmt.Println("Nama    :", A[i].nama)
			fmt.Println("Expired :", A[i].exp)
			fmt.Println("")
		}
	}

	fmt.Println("Jumlah obat hampir habis :", jumlahHampirHabis)
	fmt.Println("Jumlah obat akan expired :", jumlahAkanExpired)
}
