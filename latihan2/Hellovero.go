package main

import "fmt"

func main() {
	var kar rune
	fmt.Scan(&kar)
	if (kar == 'a') || (kar == 'i') || (kar == 'u') || (kar == 'e') || (kar == 'o') {
		fmt.Println("vokal")
	} else {
		fmt.Println("konsonan")
	}
}
