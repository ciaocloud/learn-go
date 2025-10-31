package serializer

import (
	"errors"
	"github.com/golang/protobuf/proto"
)

var NotImplementedProtoMessageError = errors.New("params do not implement proto.Message")

type Serializer interface {
	Marshall(msg interface{}) ([]byte, error)
	Unmarshall(data []byte, msg interface{}) error
}

// ProtoSerializer implements Serializer
type ProtoSerializer struct {

}

func (_ ProtoSerializer) Marshall(msg interface{}) ([]byte, error) {
	if msg == nil {
		return []byte{}, nil
	}
	 protoMsg, ok := msg.(proto.Message)
	 if !ok {
		 return nil, NotImplementedProtoMessageError
	 }
	 return proto.Marshal(protoMsg)
}

func (_ ProtoSerializer) Unmarshall(data []byte, msg interface{}) error {
	if msg == nil {
		return nil
	}
	protoMsg, ok := msg.(proto.Message)
	if !ok {
		return NotImplementedProtoMessageError
	}
	return proto.Unmarshal(data, protoMsg)
}