package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

func main() {
	// read messages.txt read at the time

	// use os.Open()
	f, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal("Cannot open the messages.txt")

	}

	str := ""
	for {
		// start reading
		data := make([]byte, 8)
		n, err := f.Read(data)
		if err != nil {
			break
		}
		data = data[:n]
		// make sure null bytes are not added
		if i := bytes.IndexByte(data, '\n'); i != -1 { // making sure the new line is not at the end of byte sequence
			// add this to the string
			str += string(data[:i])

			data = data[i+1:] // preserve that which is not part of this line but the next one (comes after \n)
			// print the string
			fmt.Printf("read: %s\n", str)
			str = ""
		}
		str += string(data)

	}
}
