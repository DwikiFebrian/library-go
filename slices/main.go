package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"Joko", "George", "Harrison", "Paul"}
	umur := []int{43, 21, 54, 69, 10}

	fmt.Println(slices.Max(umur))
	fmt.Println(slices.Max(names))
	fmt.Println(slices.Contains(names, "Paul"))
}