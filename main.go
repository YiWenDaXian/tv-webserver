package main

import "fmt"

func Print20() int {
	res := 0
	for i := 1; i <= 20; i++ {
		res += i
	}
	return res
}

func main() {
	fmt.Println("Hello, World!")
}
