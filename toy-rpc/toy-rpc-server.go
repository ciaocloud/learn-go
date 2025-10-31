package toy_rpc

import (
	"log"
	"net"
	"net/rpc"
)

type TRPCServer struct {
	Server *rpc.Server
}

func NewServer() *TRPCServer {
	return &TRPCServer{
		rpc.NewServer(),
	}
}

// Register RPC function
func (s *TRPCServer) Register(rcvr interface{}) error {
	return s.Server.Register(rcvr)
}

// Register RPC function with specified name
func (s *TRPCServer) RegisterName(name string, rcvr interface{}) error {
	return s.Server.RegisterName(name, rcvr)
}

// Serve start service
func (s *TRPCServer) Serve(listener net.Listener) {
	log.Printf("Toy RPC started on : %s\n", listener.Addr().String())
	for {
		conn, _ := listener.Accept()
		//go server.ServeCodec(jsonrpc.NewServerCodec(conn))
		go s.Server.ServeConn(conn)
	}
}
