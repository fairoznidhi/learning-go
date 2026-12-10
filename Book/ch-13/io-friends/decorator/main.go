package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type countingReader struct {
	reader    io.Reader
	bytesRead int
}

func (cr *countingReader) Read(p []byte) (int, error) {
	n, err := cr.reader.Read(p)
	cr.bytesRead += n
	return n, err
}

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
	stringReader := &countingReader{
		reader: r,
	}
	if err := printChunks(stringReader); err != nil {
		fmt.Println(err)
	}
	fmt.Printf("String bytes read: %d\n", stringReader.bytesRead)
	f, err := os.Open("data.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	fileReader := &countingReader{
		reader: f,
	}
	if err := printChunks(fileReader); err != nil {
		fmt.Println(err)
	}
	fmt.Printf("File bytes read: %d\n", fileReader.bytesRead)
}
