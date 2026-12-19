package main

import "fmt"

func main() {
	var jawab, namaBarang, buang string
	var jumlahJenis, jumlahBeli, i int
	var hargaSatuan, subtotal, totalBelanja, persenDiskon, nominalDiskon, totalBayar, uangBayar, kembalian float32

	jawab = "y"
	for jawab == "y" || jawab == "Y" {
		fmt.Println("=== KASIR TOKO MINI ===")
		for {
			fmt.Println("Masukkan jumlah jenis barang: ")
			n, err := fmt.Scan(&jumlahJenis)

			if err != nil || n != 1 || jumlahJenis <= 0 {
				fmt.Println("Jumlah jenis barang harus berupa angka bulat lebih dari 0. Masukkan lagi:")
				fmt.Scan(&buang)
				jumlahJenis = 0
				continue
			}
			break
		}
		totalBelanja = 0
		for i = 1; i <= jumlahJenis; i++ {
			fmt.Println("Barang ke-", i)
			fmt.Println("Nama barang: ")
			fmt.Scan(&namaBarang)

			fmt.Println("Harga satuan: ")
			fmt.Scan(&hargaSatuan)
			for hargaSatuan < 0 {
				fmt.Println("Harga tidak boleh negatif. Masukkan lagi: ")
				fmt.Scan(&hargaSatuan)
			}

			fmt.Println("Jumlah beli: ")
			fmt.Scan(&jumlahBeli)
			for jumlahBeli <= 0 {
				fmt.Println("Jumlah beli harus lebih dari 0. Masukkan lagi: ")
				fmt.Scan(&jumlahBeli)
			}

			subtotal = hargaSatuan * float32(jumlahBeli)
			totalBelanja = totalBelanja + subtotal
		}

		if totalBelanja > 100000 {
			persenDiskon = 0.10
		} else if totalBelanja >= 50000 {
			persenDiskon = 0.05
		} else {
			persenDiskon = 0.0
		}

		nominalDiskon = totalBelanja * persenDiskon
		totalBayar = totalBelanja - nominalDiskon

		fmt.Println("Subtotal Belanja : ", totalBelanja)
		fmt.Println("Potongan Diskon  : ", nominalDiskon)
		fmt.Println("Total Bayar      : ", totalBayar)

		fmt.Println("Masukkan uang bayar: ")
		fmt.Scan(&uangBayar)
		for uangBayar < totalBayar {
			fmt.Println("Uang pembayaran kurang! Masukkan nominal yang cukup: ")
			fmt.Scan(&uangBayar)
		}

		kembalian = uangBayar - totalBayar
		fmt.Println("Kembalian        : ", kembalian)

		fmt.Println("Transaksi lagi? (y/n): ")
		fmt.Scan(&jawab)
	}

	fmt.Println("PROGRAM SELESAI. Terima Kasih")
}
