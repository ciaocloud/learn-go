package codec

import (
	"bufio"
	"io"
	"net/rpc"
	"sync"
)

// Implement ClientCodec defined in rpc/client.go
//type ClientCodec interface {
//	WriteRequest(*Request, any) error
//	ReadResponseHeader(*Response) error
//	ReadResponseBody(any) error
//	Close() error
//}

type tRPCClientCodec struct {
	reader	io.Reader
	writer	io.Writer
	conn	io.Closer

	mutex	sync.Mutex
	pending	map[uint64]string
}

func NewClientCodec(conn io.ReadWriteCloser) rpc.ClientCodec{
	return &tRPCClientCodec{
		reader:	bufio.NewReader(conn),
		writer:	bufio.NewWriter(conn),
		conn:	conn,

		pending:	make(map[uint64]string),
	}
}

// WriteRequest writes rpc Request (header & body) to io stream
func (c *tRPCClientCodec) WriteRequest(req *rpc.Request, param any) error {
	return nil
}

// ReadResponseHeader reads rpc Response header from io stream
func (c *tRPCClientCodec) ReadResponseHeader(resp *rpc.Response) error {
	return nil
}

func (c *tRPCClientCodec) ReadResponseBody(param any) error {
	if param == nil {
		return nil
	}
	return nil
}

func (c *tRPCClientCodec) Close() error {
	return c.conn.Close()
}