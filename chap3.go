package main

import "fmt"

func main() {
	m := map[string]int{}
	m["t"] = 1
	m["0"] = 0
	m["w"] = 2
	for k, v := range m {
		fmt.Println(k, v)
	}
	val, ok := m["t"]
	fmt.Println(val, ok)
}