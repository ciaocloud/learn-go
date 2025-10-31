package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
)

type Client struct {
	id	int
	integer	int
}

type Result struct {
	job	Client
	square	int
}

var size = runtime.GOMAXPROCS(0)
var clients = make(chan Client, size)	// buffered channel used to get new client requests
var data = make(chan Result, size)	// buffered channel used to write results

func create(n int) {
	for i := 0; i < n; i++ {
		c := Client{i, i}
		clients <- c
	}
	close(clients)
}

func worker(wg *sync.WaitGroup) {
	//defer wg.Done()
	//for c := range clients {
	//	sq := c.integer * c.integer
	//	data <- Result{c, sq}
	//	time.Sleep(time.Second)
	//}
	//for {
	//	select {
	//	case c := <-clients:
	//		sq := c.integer * c.integer
	//		data <- Result{c, sq}
	//		time.Sleep(time.Second)
	//	default:
	//		wg.Done()
	//	}
	//}
	for {
		c, ok := <- clients
		if ok {
			sq := c.integer * c.integer
			data <- Result{c, sq}
			time.Sleep(time.Second)
		} else {
			fmt.Println("Client ", c.id, " done...")
			wg.Done()
		}
	}

	//wg.Done()
}

func main() {
	//fmt.Print("Compiler=", runtime.Compiler, ", ")
	//fmt.Println("machine=", runtime.GOARCH)
	//fmt.Println("Go version=", runtime.Version())
	//fmt.Printf("GOMAXPROCS=%d\n", size)
	if len(os.Args) != 3 {
		fmt.Println("args!")
		return
	}
	njobs, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	nworkers, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println(err)
		return
	}

	go create(njobs)

	finished := make(chan interface{}) // blocking channel, blocks the program until the data channel is closed
	go func() {
		for d := range data {
			fmt.Printf("Client ID: %d\t int=", d.job.id)
			fmt.Printf("%d\t square=%d\n", d.job.integer, d.square)
		}
		finished <- true	// this statement is used for unblocking the program as soon as the for loop ends, happens after data channel closed
	}()

	var wg sync.WaitGroup
	for i := 0; i < nworkers; i++ {	// nworkers # of goroutines will be created
		wg.Add(1)
		go worker(&wg)	// note that each worker sleeps for 1 sec
	}
	wg.Wait()
	close(data)

	fmt.Printf("Finished: %v\n", <-finished)
}

