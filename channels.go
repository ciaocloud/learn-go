//package main
//
//import (
//	"fmt"
//	"sync"
//)
//
//func writeToChannel(c chan int, x int) {
//	c <- x
//	close(c)
//}
//
//func printer(ch chan<- bool, t int) {
//	for i := 0; i < t; i++ {
//		ch <- true
//	}
//	close(ch)
//}
//
//func main() {
//	c := make(chan int, 1)
//
//	var waitGroup sync.WaitGroup
//	waitGroup.Add(1)
//	go func(c chan int) {
//		defer waitGroup.Done()
//		writeToChannel(c, 10)
//		fmt.Println("Exit.")
//	}(c)
//
//	fmt.Println("Read:", <-c)
//	_, ok := <-c
//	if ok {
//		fmt.Println("Channel is open!")
//	} else {
//		fmt.Println("Channel is closed!")
//	}
//
//	waitGroup.Wait()
//
//	var ch chan bool = make(chan bool)
//	//for i := 0; i < 5; i++ {
//	//	go printer(ch)
//	//}
//	go printer(ch, 5)
//
//	// Range on channels
//	// IMPORTANT: As the channel c is not closed,
//	// the range loop does not exit by its own.
//	n := 0
//	for i := range ch {
//		fmt.Print(i, " ")
//		if i == true {
//			n++
//		}
//		if n > 2 {
//			fmt.Println("n:", n)
//			//close(ch)
//			break
//		}
//	}
//
//	for i := 0; i < 15; i++ {
//		fmt.Print(<-ch, " ")
//	}
//}
//
////package main
////
////import (
////	"fmt"
////	"time"
////)
////
////func writeToChannel(c chan<- int, x int) {
////	fmt.Println("1", x)
////	c <- x
////	fmt.Println("2", x)
////}
////
////func printer(ch chan<- bool) {
////	ch <- true
////}
////
////func f2(out <-chan int, in chan<- int) {
////	x := <-out
////	fmt.Println("Read (f2):", x)
////	in <- x
////	return
////}
////
////func main() {
////	c := make(chan int)
////	go writeToChannel(c, 10)
////	time.Sleep(1 * time.Second)
////	fmt.Println("Read:", <-c)
////	time.Sleep(1 * time.Second)
////	close(c)
////
////	c1 := make(chan int, 1)
////	c2 := make(chan int, 1)
////
////	c1 <- 5
////	f2(c1, c2)
////	fmt.Println("Read (main):", <- c2)
////}

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var wg sync.WaitGroup

func add(c chan int) {
	sum := 0
	t := time.NewTimer(time.Second)
	for {
		select {
		case inp := <- c:
			sum += inp
		case <- t.C:
			c = nil
			fmt.Println(sum)
			wg.Done()
		}
	}
}

func send(c chan int) {
	for {
		c <- rand.Intn(10)
	}
}

func main() {
	c := make(chan int)
	rand.Seed(time.Now().Unix())
	wg.Add(1)
	go add(c)
	go send(c)
	wg.Wait()

	//c := make(chan int, 5)
	//counter := 10
	//for i := 0; i < counter; i++ {
	//	select {
	//	case c <- i*i:
	//		fmt.Println("about to process", i)
	//	default:
	//		fmt.Println("no space for", i)
	//	}
	//}
	//fmt.Println()
	//for {
	//	select {
	//	case n := <-c:
	//		fmt.Println("*", n, " ")
	//	default:
	//		fmt.Println("nothing left")
	//		return
	//	}
	//}
}