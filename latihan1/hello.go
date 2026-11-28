package main

import "fmt"

func main() {
	var kar rune

	for {
		fmt.Print("Masukkan huruf (ketik 0 untuk berhenti): ")
		fmt.Scanf("%c\n", &kar) // Pakai %c\n supaya tombol Enter tidak ikut terbaca di putaran berikutnya

		if kar == '0' {
			fmt.Println("Program selesai.")
			break
		}

		if (kar == 'a') || (kar == 'i') || (kar == 'u') || (kar == 'e') || (kar == 'o') {
			fmt.Println("vokal")
		} else {
			fmt.Println("konsonan")
		}
	}
}
