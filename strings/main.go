package main

import (
	"fmt"
	"strings"
)

// dipake buat manipulasi string
// .Trim(), .ToLower(), .ToUpper(), dll

func main() {
	fmt.Println(strings.Contains("Jokowi", "Joko")) // cek memuat apa engga
	fmt.Println(strings.Split("Joko Widodo", " ")) // jadi semacam arr
	fmt.Println(strings.ToLower("Joko Widodo")) // bikin jadi kecil
	fmt.Println(strings.ToUpper("Joko Widodo")) // bikin jadi gede
	fmt.Println(strings.Trim("          Jokowi                ", " ")) // motong karakter tertentu
	fmt.Println(strings.ReplaceAll(" Joko Widodo Gibran Jokowi", "Jokowi", "Koruptor")) // ganti
}