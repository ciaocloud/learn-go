package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"sync"
	"time"
)

func gen(min, max int, c chan int, end chan bool) {
	time.Sleep(time.Second)
	for {
		select {
		case c <- rand.Intn(max-min) + min:
		case <- end:
			fmt.Println("End!")
		case <- time.After(4*time.Second):
			fmt.Println("time.After()!")
			return
		}
	}
}

func main() {
	rand.Seed(time.Now().Unix())
	ch := make(chan int)
	end := make(chan bool)

	if len(os.Args) != 2 {
		fmt.Println("Need int")
		return
	}

	n, _ := strconv.Atoi(os.Args[1])
	fmt.Printf("create %d random numbers.\n", n)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		gen(0, 2*n, ch, end)
		wg.Done()
	}()

	for i := 0; i < n; i++ {
		fmt.Println("%d ", <- ch)
	}

	end <- true
	wg.Wait()
	fmt.Println("Exit...")
}
