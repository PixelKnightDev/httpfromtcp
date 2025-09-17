package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func main() {
	r, err := os.Open("messages.txt")

	if err != nil {
		fmt.Println("Error:", err)
	}

	str := ""

	for {
		data := make([]byte, 8)
		n, err := r.Read(data)

		if err == io.EOF {
			break
		}
		data = data[:n]
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			str += string(data[:i])
			data = data[i+1:]
			fmt.Printf("read: %s\n", str)
			str = ""
		}

		str += string(data)

	}

}
