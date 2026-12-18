package main

import "fmt"

func main() {
	var i, n, d, lebar int
	fmt.Scan(&n)
	if n > 0 {
		for i = 1; i < n; i++ {
			fmt.Scan(&lebar)
			if lebar > d {
				d = lebar
			}
		}
		fmt.Println(d)
	}
}
