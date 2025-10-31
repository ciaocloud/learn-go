//package main
//
//import (
//	"fmt"
//	"log"
//)
//
//func init() {
//	log.SetPrefix("tRaCe: ")
//	log.SetFlags(log.Ldate | log.Lmicroseconds | "hehe" | log.Llongfile)
//}
//
//func main() {
//	log.Println("message")
//	//log.Fatalln("fatal msg")
//	//log.Panicln("panic msg")
//	fmt.Println("hehe")
//}


package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	var b bytes.Buffer
	b.Write([]byte("Hello "))
	fmt.Fprintf(&b, "world!")
	b.WriteTo(os.Stdout)
}