package main

import "fmt"

func main() {
	var jawab, namaBarang, buang string
	var jumlahJenis, jumlahBeli, i, n int
	var hargaSatuan, subTotal, totalBelanja, persenDiskon, nominalDiskon, totalBayar, uangBayar, kembalian float32
	var adaError bool
	var err error

	jawab = "y"
	for jawab == "y" || jawab == "Y" {
		fmt.Println("=== KASIR TOKO MINI ===")

		jumlahJenis = 0
		fmt.Print("Masukkan jumlah jenis barang: ")
		for jumlahJenis <= 0 {
			n, err = fmt.Scan(&jumlahJenis)
			adaError = err != nil
			if adaError || n != 1 || jumlahJenis <= 0 {
				fmt.Print("Harus angka bulat > 0: ")
				fmt.Scanln(&buang)
				jumlahJenis = 0
			}
		}

		totalBelanja = 0
		for i = 1; i <= jumlahJenis; i++ {
			fmt.Println("Barang ke-", i)

			fmt.Print("Nama barang: ")
			fmt.Scan(&namaBarang)

			hargaSatuan = -1
			fmt.Print("Harga satuan: ")
			for hargaSatuan < 0 {
				n, err = fmt.Scan(&hargaSatuan)
				adaError = err != nil
				if adaError || n != 1 || hargaSatuan < 0 {
					fmt.Print("Harga tidak boleh negatif / harus angka. Masukkan lagi: ")
					fmt.Scanln(&buang)
					hargaSatuan = -1
				}
			}

			jumlahBeli = 0
			fmt.Print("Jumlah beli: ")
			for jumlahBeli <= 0 {
				n, err = fmt.Scan(&jumlahBeli)
				adaError = err != nil
				if adaError || n != 1 || jumlahBeli <= 0 {
					fmt.Print("Jumlah beli harus angka bulat > 0. Masukkan lagi: ")
					fmt.Scanln(&buang)
					jumlahBeli = 0
				}
			}

			subTotal = hargaSatuan * float32(jumlahBeli)
			totalBelanja = totalBelanja + subTotal
		}

		if totalBelanja > 100000 {
			persenDiskon = 0.10
		} else {
			if totalBelanja >= 50000 {
				persenDiskon = 0.05
			} else {
				persenDiskon = 0.0
			}
		}

		nominalDiskon = totalBelanja * persenDiskon
		totalBayar = totalBelanja - nominalDiskon

		fmt.Println("Subtotal Belanja : ", totalBelanja)
		fmt.Println("Potongan Diskon  : ", nominalDiskon)
		fmt.Println("Total Bayar      : ", totalBayar)

		uangBayar = -1
		fmt.Print("Masukkan uang bayar: ")
		for uangBayar < totalBayar {
			n, err = fmt.Scan(&uangBayar)
			adaError = err != nil
			if adaError || n != 1 {
				fmt.Print("Uang bayar harus berupa angka. Masukkan lagi: ")
				fmt.Scanln(&buang)
				uangBayar = -1
			} else {
				if uangBayar < totalBayar {
					fmt.Print("Uang pembayaran kurang! Masukkan nominal yang cukup: ")
				}
			}
		}

		kembalian = uangBayar - totalBayar
		fmt.Println("Kembalian        : ", kembalian)

		jawab = ""
		fmt.Print("Transaksi lagi? (y/n): ")
		for jawab != "y" && jawab != "Y" && jawab != "n" && jawab != "N" {
			n, err = fmt.Scan(&jawab)
			adaError = err != nil
			if adaError || n != 1 || (jawab != "y" && jawab != "Y" && jawab != "n" && jawab != "N") {
				fmt.Print("Masukkan y atau n: ")
				fmt.Scanln(&buang)
				jawab = ""
			}
		}
	}

	fmt.Println("PROGRAM SELESAI. Terima Kasih")
}
