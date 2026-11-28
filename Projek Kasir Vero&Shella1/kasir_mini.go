package main

import "fmt"

func main() {
	var jawab, namaBarang string
	var jumlahBeli, jumlahJenis, i int
	var hargaSatuan, subTotal, totalBelanja, persenDiskon, nominalDiskon, totalBayar, uangBayar, kembalian float32

	jawab = "y"
	for jawab == "y" || jawab == "Y" {
		fmt.Println("==KASIR TOKO MINI==")
		fmt.Println("Masukkan jumlah jenis barang: ")
		fmt.Scan(&jumlahJenis)
		for jumlahJenis <= 0 {
			fmt.Println("Jumlah jenis barang harus lebih dari 0. Masukkan lagi: ")
			fmt.Scan(&jumlahJenis)
		}

		totalBelanja = 0
		i = 1
		for i <= jumlahJenis {
			fmt.Println("Barang Ke-", i)
			fmt.Println("Nama Barang: ")
			fmt.Scan(&namaBarang)

			fmt.Println("Harga Satuan: ")
			fmt.Scan(&hargaSatuan)
			for hargaSatuan < 0 {
				fmt.Println("Harga tidak boleh negatif. Masukkan lagi: ")
				fmt.Scan(&hargaSatuan)
			}

			fmt.Println("jumlahBeli: ")
			fmt.Scan(&jumlahBeli)
			for jumlahBeli <= 0 {
				fmt.Println("Jumlah beli harus lebih dari 0. Masukkan lagi: ")
				fmt.Scan(&jumlahBeli)
			}

			subTotal = hargaSatuan * float32(jumlahBeli)
			totalBelanja = totalBelanja + subTotal
			i = i + 1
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
		fmt.Println("Subtotal Belanja: ", totalBelanja)
		fmt.Println("Potongan Diskon: ", nominalDiskon)
		fmt.Println("Total Bayar: ", totalBayar)

		fmt.Println("Masukkan Uang Bayar: ")
		fmt.Scan(&uangBayar)
		for uangBayar < totalBayar {
			fmt.Println("Uang Pembayaran Kurang! Masukkan nominal yang cukup: ")
			fmt.Scan(&uangBayar)
		}

		kembalian = uangBayar - totalBayar
		fmt.Println("kembalian: ", kembalian)
		fmt.Println("Transaksi lagi? (y/n): ")
		fmt.Scan(&jawab)
	}
	fmt.Println("PROGRAM SELESAI. Terima Kasih")
}
