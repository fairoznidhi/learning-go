package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

func writeMessage(w io.Writer, message string) error {
	_, err := w.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("writing message: %w", err)
	}
	return nil
}

func main() {
	message := "Learning Go"
	if err := writeMessage(os.Stdout, message+"\n"); err != nil { //terminal
		log.Fatal(err)
	}
	var buf bytes.Buffer
	if err := writeMessage(&buf, message); err != nil { //memory
		log.Fatal(err)
	}
	fmt.Println(buf.String())
}
