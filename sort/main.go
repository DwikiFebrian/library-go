package main

import (
	"fmt"
	"sort"
)

type User struct {
	Nama string
	Umur int
}

type UserSlice []User

func (s UserSlice) Len() int {
	return len(s)
}

func (s UserSlice) Less(i, j int) bool {
	return s[i].Umur < s[j].Umur
} 

func (s UserSlice) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func main() {

	user := []User{
		{"Budi", 19},
		{"Jajang", 32},
		{"Jokowi", 69},
		{"Papale", 43},
	}

	sort.Sort(UserSlice(user))

	fmt.Println(user)
}