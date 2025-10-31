package serializer

import (
	"encoding/binary"
	"errors"
	"sync"
)

var HeaderUnmarshallError = errors.New("Error during header unmarshal")

type RequestHeader struct {
	sync.RWMutex
	Method	string
	ID	uint64
	RequestLen	uint32
	Checksum	uint32
}

func (rh *RequestHeader) Marshall() []byte {
	rh.RLock()
	defer rh.RUnlock()

	i := 0
	header := make([]byte, 100)

	//idx += io.WriteString()
	i += writeString(header[i:], rh.Method)
	i += binary.PutUvarint(header[i:], rh.ID)
	i += binary.PutUvarint(header[i:], uint64(rh.RequestLen))

	binary.LittleEndian.PutUint32(header[i:], rh.Checksum)
	i += 4 // uint32 size is 4
	return header[:i]
}

func writeString(data []byte, str string) int {
	n := binary.PutUvarint(data, uint64(len(str)))
	copy(data[n:], str)
	n += len(str)
	return n
}

func readString(data []byte) (string, int) {
	n := 0
	length, size := binary.Uvarint(data)
	n += size
	str := string(data[n : n+int(length)])
	n += len(str)
	return str, n
}

func (rh *RequestHeader) Unmarshall(data []byte) (err error) {
	rh.RLock()
	defer rh.RUnlock()

	if len(data) == 0 {
		return HeaderUnmarshallError
	}
	defer func() {
		if r := recover(); r != nil {
			err = HeaderUnmarshallError
		}
	}()

	i, size := 0, 0

	rh.Method, size = readString(data[i:])
	i += size
	rh.ID, size = binary.Uvarint(data[i:])
	i += size
	reqLen, size := binary.Uvarint(data[i:])
	rh.RequestLen = uint32(reqLen)
	i += size
	rh.Checksum = binary.LittleEndian.Uint32(data[i:])
	return
}

func (rh *RequestHeader) Reset() {
	rh.Lock()
	defer rh.Unlock()
	rh.ID = 0
	rh.Method = ""
	rh.RequestLen = 0
}

type ResponseHeader struct {
	sync.RWMutex
	ID	uint64
	Error	string
	ResponseLen	uint32
	Checksum	uint32
}

