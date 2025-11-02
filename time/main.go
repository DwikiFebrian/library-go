package main

import (
	"fmt"
	"time"
)

// time.Now()
// time.Date()
// time.Parsing(layout, string)

func main() {

	now := time.Now()
	fmt.Println(now)

	utc := time.Date(2010, time.February, 12, 0, 0, 1, 2, time.UTC)
	fmt.Println(utc)
	fmt.Println(utc.Local())

	formatter := "2006-01-02 15:04:05"
	jam := "2020-10-12 10:10:10"
	tume, err := time.Parse(formatter, jam)

	if err == nil {
		fmt.Println(tume)
	} else {
		fmt.Println("error", err.Error())
	}

	var durasi1 time.Duration = time.Second * 100
	var durasi2 time.Duration = time.Minute * 2
	var durasi3 time.Duration = durasi2 - durasi1

	fmt.Println(durasi3)
}