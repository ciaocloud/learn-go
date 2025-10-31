package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"sync"
	"time"
)

var rch = make(chan int)
var wch = make(chan int)

func set(newval int) {
	wch <- newval
}

func read() int {
	return <- rch
}

func monitor() {
	var val int
	for {
		select {
		case newval := <- wch:
			val = newval
			fmt.Printf("%d ", val)
		case rch <- val:
		}
	}
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("arg")
		return
	}
	n, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("create %d random nums.\n", n)
	rand.Seed(time.Now().Unix())
	go monitor()

	var wg sync.WaitGroup
	for r := 0; r < n; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			set(rand.Intn(10 * n))
		}()
	}
	wg.Wait()
	fmt.Printf("\nLast val: %d\n", read())
}
