package main

import (
	"awesomeProject/toy-rpc/starter-kit/common"
	"fmt"
	"net"
	"net/http"
	"net/rpc"
)


func DefaultHandler(rw http.ResponseWriter, req *http.Request) {
	//io.WriteString(rw, "RPC Sever live!")
	fmt.Fprintf(rw, "Serving: %s. RPC Sever live!\n", req.URL.Path)
	fmt.Printf("Served: %s\n", req.Host)
}

func main() {
	auburn := common.NewCollege()

	//rpc.Register(auburn)
	//rpc.HandleHTTP()
	//
	//http.HandleFunc("/", DefaultHandler)
	//http.ListenAndServe(common.PORT, nil)

	server := rpc.NewServer()
	server.Register(auburn)

	listener, _ := net.Listen("tcp", "127.0.0.1"+common.PORT)
	for {
		conn, _ := listener.Accept()
		//go server.ServeCodec(jsonrpc.NewServerCodec(conn))
		go server.ServeConn(conn)
	}
}
