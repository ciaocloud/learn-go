package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	buf := []byte("Data to write, haha\n")

	fname := "f1.txt"
	f1, err := os.Create(fname)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f1.Close()
	//fmt.Fprintf(f1, string(buf))

	//n, err := f1.WriteString(string(buf))
	//fmt.Printf("wrote %d bytes", n)

	//w := bufio.NewWriter(f1)
	//n, err := w.WriteString(string(buf))
	//fmt.Printf("wrote %d bytes", n)
	//w.Flush()

	for i := 0; i < 5; i++ {
		n, err := io.WriteString(f1, string(buf))
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("wrote %d bytes\n", n)
	}

	f1, err = os.OpenFile(fname, os.O_APPEND | os.O_CREATE | os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f1.Close()

	//n, err := f1.Write([]byte("Some more data at the end.\n"))
	//n, err := f1.WriteString(string([]byte("Some more data at the end.\n")))
	w := bufio.NewWriter(f1)
	n, err := w.Write([]byte("Some more data at the end.~\n"))
	if err != nil {
		fmt.Println(err)
		return
	}
	w.Flush()
	fmt.Printf("wrote %d bytes\n", n)
}
