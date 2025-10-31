package main

import (
	"fmt"
	"crypto/rand"
	"encoding/base64"
)

func genBytes(n int64) ([]byte, error){
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func genPass(s int64) (string, error) {
	b, err := genBytes(s)
	return base64.URLEncoding.EncodeToString(b), err
}

func main() {
	//MIN := 0
	//MAX := 100
	//TOTAL := 100
	//SEED := time.Now().Unix()
	//
	//rand.Seed(SEED)
	//for i := 0; i < TOTAL; i++ {
	//	fmt.Print(random(MIN, MAX))
	//	fmt.Print(" ")
	//}

	//rand.Seed(SEED)
	//fmt.Println(getString(8))

	mypass, err := genPass(20)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(mypass[:20])
}