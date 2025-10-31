package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"

	//"regexp"
)

func ByLine(fname string) error {
	f, err := os.Open(fname)
	if err != nil {
		return err
	}
	defer f.Close()

	r := bufio.NewReader(f)
	for {
		line, err := r.ReadString('\n')
		//line, _, err := r.ReadLine()
		if err == io.EOF {
			if len(line) != 0 {
				fmt.Println(line)
			}
			break
		} else if err != nil {
			fmt.Println(err)
			break
		}
		//fmt.Print(line)
		// // by word
		//pat := regexp.MustCompile("[^\\s]+")
		//words := pat.FindAllString(line, -1)
		//for i := 0; i < len(words); i++ {
		//	fmt.Println(words[i])
		//}
		// // by char
		for _, x := range line {
			fmt.Print(string(x))
		}
	}
	return nil
}

func main() {
	args := os.Args
	if len(args) == 1 {
		fmt.Printf("args!")
		return
	}
	for _, fname := range args[1:] {
		err := ByLine(fname)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func readSize(f *os.File, size int) []byte {
	buf := make([]byte, size)
	n, err := f.Read(buf)
	if err == io.EOF {
		return nil
	}
	if err != nil {
		fmt.Println(err)
		return nil
	}
	return buf[0:n]
}