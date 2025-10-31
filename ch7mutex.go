package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

var m sync.Mutex
var v1 int

func read() int {
	m.Lock()
	a := v1
	m.Unlock()
	return a
}

func change(i int) {
	m.Lock()
	time.Sleep(time.Second)
	v1 += 1
	if v1 == 3 {
		v1 = 0
		fmt.Print("* ")
	}
	m.Unlock()
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("arg")
		return
	}
	nGr, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	var wg sync.WaitGroup
	fmt.Printf("%d ", read())
	for i := 0; i < nGr; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			change(i)
			fmt.Printf(" -> %d", read())
		}(i)
	}
	wg.Wait()
	fmt.Printf(",-> %d\n", read())
}

package main

import (
	"fmt"
	"sync"
	"time"
)

var Pswd *secret
var wg sync.WaitGroup

type secret struct {
	RWM sync.RWMutex
	pswd string
}

func change(pass string) {
	fmt.Println("Change()")
	Pswd.RWM.Lock()
	fmt.Println("WLOCK")
	time.Sleep(4 * time.Second)
	Pswd.pswd = pass
	Pswd.RWM.Unlock()
	fmt.Println("W Unlocked")
}

func show() {
	defer wg.Done()
	Pswd.RWM.RLock()
	fmt.Println("RLOCK")
	time.Sleep(15 * time.Second)
	fmt.Println("Pass val:", Pswd.pswd)
	defer Pswd.RWM.RUnlock()
}

func main()  {
	Pswd = &secret{pswd: "mypass"}
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go show()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		change("123456")
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		change("43210")
	}()
	wg.Wait()
	fmt.Println("at last, pswd=", Pswd.pswd)
}
