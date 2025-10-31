package main
import (
	"fmt"
	"os"
	"math/rand"
	"strconv"
	"time"
)

type Entry struct {
	Name	string
	Surname	string
	Tel		string
}

var DATA = []Entry{}

func search(key string) *Entry {
	for i, v := range DATA {
		if v.Tel == key {
			return &DATA[i]
		}
	}
	return nil
}

func list() {
	for _, v := range DATA {
		fmt.Println(v)
	}
}

var MIN = 0
var MAX = 26

func random(min, max int) int {
	return rand.Intn(max - min) + min
}

func getString(l int64) string {
	startChar := "A"
	temp := ""
	var i int64 = 1
	for {
		myRand := random(MIN, MAX)
		newChar := string(startChar[0] + byte(myRand))
		temp = temp + newChar
		if i == l {
			break
		}
		i++
	}
	return temp
}

func populate(n int, s []Entry) {
	for i := 0; i < n; i++ {
		name := getString(4)
		surname := getString(5)
		n := strconv.Itoa(random(100, 199))
		DATA = append(DATA, Entry{name, surname, n})
	}
}

func main() {
	args := os.Args
	if len(args) == 1 {
		exe := args[0]
		fmt.Println("Usage: %s search|list <arguments>\n", exe)
		return
	}
	DATA = append(DATA, Entry{"Xing", "W", "123"})
	DATA = append(DATA, Entry{"Dargo", "w", "456"})
	DATA = append(DATA, Entry{"A", "BC", "897"})

	SEED := time.Now().Unix()
	rand.Seed(SEED)

	n := 100
	populate(n, DATA)
	fmt.Printf("DATA has %d entries.\n", n)

	switch args[1] {
	case "search":
		if len(args) != 3 {
			fmt.Println("Usage: search Surname")
			return
		}
		result := search(args[2])
		if result == nil {
			fmt.Println("Entry not found:", args[2])
			return
		}
		fmt.Println(*result)
	case "list":
		list()
	default:
		fmt.Println("Not a valid option")
	}
}