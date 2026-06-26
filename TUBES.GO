package main

import "fmt"

type peserta struct {
	ID int
	Nama string
	TanggalDaftar string
	BidangMinat string
	Aktif bool
}

const NMAX = 100

var dataPeserta [NMAX]peserta
var jumlahPeserta int

func main() {
	var pilihan int

	for {
		fmt.Println("=== KURSUSLN ===")
		fmt.Println("1. Tambah Peserta")
		fmt.Println("2. Tampilkan Peserta")
		fmt.Println("3. Ubah Peserta")
		fmt.Println("4. Hapus Peserta")
		fmt.Println("5. Cari Bidang Minat")
		fmt.Println("6. Urutkan ID")
		fmt.Println("7. Urutkan Nama")
		fmt.Println("8. Cari Nama")
		fmt.Println("9. Statistik Peserta")
		fmt.Println("0. Keluar")
		fmt.Print("Pilihan : ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tambahPeserta()

		case 2:
			tampilPeserta()

		case 3:
			ubahPeserta()

		case 4:
			hapusPeserta()

		case 5:
			cariBidangMinat()

		case 6:
			selectionSortID()

		case 7:
			insertionSortNama()

		case 8:
			cariNamaBinary()

		case 9:
			statistikPeserta()

		case 0:
			fmt.Println("Program selesai")
			return

		default:
			fmt.Println("Pilihan tidak valid")
		}

	}
}

func tambahPeserta() {
	fmt.Println("\n=== Tambah Peserta ===")

	fmt.Print("ID : ")
	fmt.Scan(&dataPeserta[jumlahPeserta].ID)

	fmt.Print("Nama : ")
	fmt.Scan(&dataPeserta[jumlahPeserta].Nama)

	fmt.Print("Tanggal Daftar : ")
	fmt.Scan(&dataPeserta[jumlahPeserta].TanggalDaftar)

	fmt.Print("Bidang Minat : ")
	fmt.Scan(&dataPeserta[jumlahPeserta].BidangMinat)

	fmt.Print("Status Aktif (true/false) : ")
	fmt.Scan(&dataPeserta[jumlahPeserta].Aktif)

	jumlahPeserta++

	fmt.Println("Data berhasil ditambahkan")
}

func tampilPeserta() {

	fmt.Println("\n=== Data Peserta ===")

	if jumlahPeserta == 0 {
		fmt.Println("Belum ada data")
		return
	}

	for i :=0; i < jumlahPeserta; i++ {

		fmt.Println("-------------------")
		fmt.Println("ID            :", dataPeserta[i].ID)
		fmt.Println("Nama          :", dataPeserta[i].Nama)
		fmt.Println("Tanggal       :", dataPeserta[i].TanggalDaftar)
		fmt.Println("Bidang Minat  :", dataPeserta[i].BidangMinat)
		fmt.Println("Aktif         :", dataPeserta[i].Aktif)
	}
}

func cariIndexID(id int) int {

	for i := 0; i < jumlahPeserta; i++ {

		if dataPeserta[i].ID == id && dataPeserta[i].BidangMinat == "" {
			return i
		}
	}

	return -1
}

func ubahPeserta() {
	var idCari int
	var status int

	fmt.Println("\n=== UBAH PESERTA ===")

	fmt.Print("Masukkan ID yang ingin diubah: ")
	fmt.Scan(&idCari)

	posisi := cariIndexID(idCari)

	if posisi != -1 {
		fmt.Println("Data ditemukan")

		fmt.Print("Nama Baru: ")
		fmt.Scan(&dataPeserta[posisi].Nama)

		fmt.Print("Tanggal Daftar Baru: ")
		fmt.Scan(&dataPeserta[posisi].TanggalDaftar)

		fmt.Print("Bidang Minat Baru: ")
		fmt.Scan(&dataPeserta[posisi].BidangMinat)

		fmt.Println("Status Aktif")
		fmt.Println("1. Aktif")
		fmt.Println("2. Tidak Aktif")
		fmt.Print("Pilih: ")
		fmt.Scan(&status)

		if status == 1 {
			dataPeserta[posisi].Aktif = true
		} else {
			dataPeserta[posisi].Aktif = false
		}

		fmt.Println("Data berhasil diubah")

	} else {

		fmt.Println("ID tidak ditemukan")
	}
}

func hapusPeserta() {
	var idCari int

	fmt.Println("\n=== HAPUS PESERTA ===")

	fmt.Print("Masukkan ID yang ingin dihapus: ")
	fmt.Scan(&idCari)

	posisi := cariIndexID(idCari)

	if posisi != -1 {

		for i := posisi; i < jumlahPeserta-1; i++ {

			dataPeserta[i] = dataPeserta[i+1]
		}

		jumlahPeserta--

		fmt.Println("Data berhasil dihapus")

	} else {

		fmt.Println("ID tidak ditemukan")
	}
}

func cariBidangMinat() {
	var minat string
	var ditemukan bool

	fmt.Println("\n=== CARI BIDANG MINAT ===")
	fmt.Print("Masukkan bidang minat: ")
	fmt.Scan(&minat)
    ditemukan = false

	for i := 0; i < jumlahPeserta; i++ {
		if dataPeserta[i].BidangMinat == minat {
			fmt.Println("-------------------")
			fmt.Println("ID :", dataPeserta[i].ID)
			fmt.Println("Nama :", dataPeserta[i].Nama)
			fmt.Println("Bidang :", dataPeserta[i].BidangMinat)

			ditemukan = true
		}
	}
	if !ditemukan {
		fmt.Println("Data tidak ditemukan")
	}

func selectionSortID() {
	var min int
	var temp peserta
	for i := 0; i < jumlahPeserta-1; i++ {
		min = i

		for j := i + 1; j < jumlahPeserta; j++ {
			if dataPeserta[j].ID < dataPeserta[min].ID {
				min = j
			}
		}
		temp = dataPeserta[i]
		dataPeserta[i] = dataPeserta[min]
		dataPeserta[min] = temp
	}
	fmt.Println("Data berhasil diurutkan berdasarkan ID")
}

func insertionSortNama() {
	var temp peserta
	var j int
	for i := 1; i < jumlahPeserta; i++ {
		temp = dataPeserta[i]
		j = i - 1

		for j >= 0 && dataPeserta[j].Nama > temp.Nama {
			dataPeserta[j+1] = dataPeserta[j]
			j--
		}
		dataPeserta[j+1] = temp
	}
	fmt.Println("Data berhasil diurutkan berdasarkan nama")
}

func cariNamaBinary() {
	var namaCari string
	fmt.Println("\n=== CARI NAMA ===")
	fmt.Print("Masukkan Nama")
	fmt.Scan(&namaCari)

	kiri := 0
	kanan := jumlahPeserta - 1
	for kiri <= kanan {
		mid := (kiri + kanan) / 2
		if dataPeserta[mid].Nama == namaCari {
			fmt.Println("Data ditemukan")
			fmt.Println("ID           :", dataPeserta[mid].ID)
			fmt.Println("Nama         :", dataPeserta[mid].Nama)
			fmt.Println("Tanggal      :", dataPeserta[mid].TanggalDaftar)
			fmt.Println("Bidang Minat :", dataPeserta[mid].BidangMinat)
			fmt.Println("Aktif        :", dataPeserta[mid].Aktif)
			return
		} else if namaCari > dataPeserta[mid].Nama {
			kiri = mid + 1
		} else {
			kanan = mid - 1
		}
	}
	fmt.Println("Data tidak ditemukan")
}

func statistikPeserta() {
	var programming, uiux, datascience, cybersecurity, aktif int
	for i := 0; i < jumlahPeserta; i++ {
		if  dataPeserta[i].Nama == "" {

		}
		if dataPeserta[i].BidangMinat == "Programming" {
			programming++
		}
		if dataPeserta[i].BidangMinat == "UIUX" {
			uiux++
		}
		if dataPeserta[i].BidangMinat == "DataScience" {
			datascience++
		}
		if dataPeserta[i].BidangMinat == "CyberSecurity" {
			cybersecurity++
		}
		if dataPeserta[i].Aktif {
			aktif++
		}
	}
	fmt.Println("\n=== STATISTIK PESERTA ===")

	fmt.Println("Programming   :", programming)
	fmt.Println("UIUX          :", uiux)
	fmt.Println("DataScience   :", datascience)
	fmt.Println("CyberSecurity :", cybersecurity)

	fmt.Println("Total Aktif   :", aktif)

}