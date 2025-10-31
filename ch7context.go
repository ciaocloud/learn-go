//package main
//
//import (
//	"context"
//	"fmt"
//	"os"
//	"strconv"
//	"time"
//)
//
//func f1(t int) {
//	c1 := context.Background()	// intialize an empty Context
//	c1, cancel := context.WithCancel(c1)	// cancel is a function
//	defer cancel()
//
//	go func() {
//		time.Sleep(4 * time.Second)
//		cancel()
//	}()
//
//	select {
//	case <- c1.Done():
//		fmt.Println("f1() Done:", c1.Err())
//		return
//	case r := <- time.After(time.Duration(t) * time.Second):
//		fmt.Println("f1():", r)
//	}
//	return
//}
//
//func f2(t int) {
//	c2 := context.Background()
//	c2, cancel := context.WithTimeout(c2, time.Duration(t) * time.Second)
//	defer cancel()
//
//	go func() {
//		time.Sleep(4 * time.Second)
//		cancel()
//	}()
//
//	select {
//	case <- c2.Done():
//		fmt.Println("f2() Done:", c2.Err())
//		return
//	case r := <- time.After(time.Duration(t) * time.Second):
//		fmt.Println("f2():", r)
//	}
//	return
//}
//
//func f3(t int) {
//	c3 := context.Background()
//	deadline := time.Now().Add(time.Duration(2*t) * time.Second)
//	c3, cancel := context.WithDeadline(c3, deadline)
//	defer cancel()
//
//	go func() {
//		time.Sleep(4 * time.Second)
//		cancel()
//	}()
//
//	select {
//	case <- c3.Done():
//		fmt.Println("f3() Done:", c3.Err())
//		//returnx
//	case r := <- time.After(time.Duration(t) * time.Second):
//		fmt.Println("f3():", r)
//	}
//	return
//}
//
//func main() {
//	if len(os.Args) != 2 {
//		fmt.Println("arg!")
//		return
//	}
//	delay, err := strconv.Atoi(os.Args[1])
//	if err != nil {
//		fmt.Println(err)
//		return
//	}
//	fmt.Println("Delay=", delay)
//
//	f1(delay)
//	f2(delay)
//	f3(delay)
//}

package main

import (
	"context"
	"fmt"
)

type aKey string

func searchKey(ctx context.Context, k aKey) {
	v := ctx.Value(k)
	if v != nil {
		fmt.Println("found value:", v)
		return
	} else {
		fmt.Println("key not found:", k)
	}
}

func main() {
	myKey := aKey("mySecretVal")
	ctx := context.WithValue(context.Background(), myKey, "mysecret")
	searchKey(ctx, myKey)

	searchKey(ctx, aKey("notthere"))
	emptyCtx := context.TODO()
	searchKey(emptyCtx, myKey)
}