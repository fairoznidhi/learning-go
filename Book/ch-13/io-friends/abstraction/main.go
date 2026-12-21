package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func printChunks(r io.Reader) error {
	buf := make([]byte, 4)
	for {
		n, err := r.Read(buf)
		chunk := buf[:n]
		fmt.Printf("n:%d, data:%q, err:%v\n", n, chunk, err)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading from source: %w", err)
		}
	}
}

func main() {
	r := strings.NewReader("Learning Go")
	if err := printChunks(r); err != nil {
		fmt.Println(err)
	}

	f, err := os.Open("data.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	if err := printChunks(f); err != nil {
		fmt.Println(err)
	}
}
