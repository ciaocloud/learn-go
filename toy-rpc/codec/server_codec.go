package codec

import (
	"bufio"
	"io"
	"net/rpc"
	"sync"
)

type tRPCServerCodec struct {
	reader	io.Reader
	writer	io.Writer
	conn	io.Closer

	mutex	sync.Mutex
	seq		uint64
	pending	map[uint64]string
}

func NewServerCodec(conn io.ReadWriteCloser) rpc.ServerCodec {
	return &tRPCServerCodec{
		reader: bufio.NewReader(conn),
		writer: bufio.NewWriter(conn),
		conn:	conn,
		pending: make(map[uint64]string),
	}
}

//type ServerCodec interface {
//	ReadRequestHeader(*Request) error
//	ReadRequestBody(any) error
//	WriteResponse(*Response, any) error
//
//	// Close can be called multiple times and must be idempotent.
//	Close() error
//}

func (s *tRPCServerCodec) ReadRequestHeader(req *rpc.Request) error {
	return nil
}

func (s *tRPCServerCodec) ReadRequestBody(param any) error {
	return nil
}

func (s *tRPCServerCodec) WriteResponse(r *rpc.Response, param any) error {
	s.mutex.Lock()
	delete(s.pending, r.Seq)
	s.mutex.Unlock()

	s.writer.(*bufio.Writer).Flush()
	return nil
}

func (s *tRPCServerCodec) Close() error {
	return s.conn.Close()
}