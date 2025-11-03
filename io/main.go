package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	input := strings.NewReader("ini adalah string kata-kata\ndengan garis baru ya guys\n")

	reader := bufio.NewReader(input)

	for {
		baris, _, err := reader.ReadLine()
		if err == io.EOF {
			break
		}

		fmt.Println(string(baris))
	}

	writer := bufio.NewWriter(os.Stdout)
	writer.WriteString("halo dunia\n")
	writer.WriteString("bapak jok\n")

	writer.Flush()
}