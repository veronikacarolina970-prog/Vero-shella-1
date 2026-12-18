package main

import "fmt"

func main() {
	var kar rune

	for {
		fmt.Print("Masukkan huruf: ")
		fmt.Scanf("%c\n", &kar)

		if (kar == 'a') || (kar == 'i') || (kar == 'u') || (kar == 'e') || (kar == 'o') ||
			(kar == 'A') || (kar == 'I') || (kar == 'U') || (kar == 'E') || (kar == 'O') {
			fmt.Println("vokal")
		} else {
			fmt.Println("konsonan")
		}
	}
}
