package main

import "fmt"

func main() {
	const lamaPinjam = 7
	const dendaPerHari = 2000
	const hariPerBulan = 30

	var nama, nim, judulBuku string
	var tglPinjam, blnPinjam int
	var tglDeadline, blnDeadline int
	var tglKembali, blnKembali int
	var hariTelat, totalDenda int

	// INPUT PEMINJAMAN
	fmt.Println("=== FORM PEMINJAMAN BUKU ===")
	fmt.Print("Masukkan Nama Mahasiswa      : ")
	fmt.Scan(&nama)
	fmt.Print("Masukkan NIM                 : ")
	fmt.Scan(&nim)
	fmt.Print("Masukkan Judul Buku          : ")
	fmt.Scan(&judulBuku)
	fmt.Print("Masukkan Tanggal Pinjam      : ")
	fmt.Scan(&tglPinjam)
	fmt.Print("Masukkan Bulan Pinjam (1-12) : ")
	fmt.Scan(&blnPinjam)

	// HITUNG DEADLINE
	tglDeadline = tglPinjam
	blnDeadline = blnPinjam

	for i := 1; i <= lamaPinjam; i++ {
		tglDeadline++
		if tglDeadline > hariPerBulan {
			tglDeadline = 1
			blnDeadline++
			if blnDeadline > 12 {
				blnDeadline = 1
			}
		}
	}

	fmt.Println("\n--- STRUK PEMINJAMAN ---")
	fmt.Printf("Peminjam : %s (%s)\n", nama, nim)
	fmt.Printf("Buku     : %s\n", judulBuku)
	fmt.Printf("Pinjam   : %d/%d\n", tglPinjam, blnPinjam)
	fmt.Printf("Deadline : %d/%d\n", tglDeadline, blnDeadline)

	// PENGEMBALIAN & HITUNG DENDA
	fmt.Println("\n=== FORM PENGEMBALIAN BUKU ===")
	fmt.Print("Masukkan Tanggal Kembali      : ")
	fmt.Scan(&tglKembali)
	fmt.Print("Masukkan Bulan Kembali (1-12) : ")
	fmt.Scan(&blnKembali)

	// HITUNG HARI TELAT
	totalDeadline := ((blnDeadline - 1) * hariPerBulan) + tglDeadline
	totalKembali := ((blnKembali - 1) * hariPerBulan) + tglKembali

	hariTelat = totalKembali - totalDeadline

	// Kalau Desember-Januari
	if hariTelat < -7 {
		hariTelat = hariTelat + 360
	}

	if hariTelat >= 353 {
		hariTelat = hariTelat - 360
	}

	// OUTPUT DENDA
	fmt.Println("\n--- HASIL PENGEMBALIAN ---")
	if hariTelat > 0 {
		totalDenda = hariTelat * dendaPerHari
		fmt.Printf("Status : TELAT %d hari\n", hariTelat)
		fmt.Printf("Denda  : Rp%d\n", totalDenda)
	} else {
		totalDenda = 0
		fmt.Println("Status : Tepat waktu")
		fmt.Println("Denda  : Rp0")
	}
}
