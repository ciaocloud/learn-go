package toy_rpc

import (
	"io"
	"net/rpc"
)

type TRPCClient struct {
	Client *rpc.Client
}

type options struct {
	a int
	b string
}

type Option func(o *options)

func NewClient(conn io.ReadWriteCloser) *TRPCClient {
	return &TRPCClient{
		Client: rpc.NewClient(conn),
	}
}

func (c *TRPCClient) Call(serviceMethod string, args any, reply any) error {
	return c.Client.Call(serviceMethod, args, reply)
}

func (c *TRPCClient) AsyncCall(serviceMethod string, args any, reply any) chan *rpc.Call {
	return c.Client.Go(serviceMethod, args, reply, nil).Done
}

//// Call invokes the named function, waits for it to complete, and returns its error status.
//func (client *Client) Call(serviceMethod string, args any, reply any) error {
//	call := <-client.Go(serviceMethod, args, reply, make(chan *Call, 1)).Done
//	return call.Error
//}