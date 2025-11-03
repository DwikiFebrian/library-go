package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	csvString := "Joko,Widodo\n" +
	"Gibran,Cahaya,Keemasan\n" +
	"Babayo,NdakTau,TanyaSaya"

	reader := csv.NewReader(strings.NewReader(csvString))

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		fmt.Println(record)
	}

	writer := csv.NewWriter(os.Stdout)

	_ = writer.Write([]string{"Joko, WIdodo, Mhuh"})
	_ = writer.Write([]string{"Babayo, Mbuh, Dodo"})

	writer.Flush()
}