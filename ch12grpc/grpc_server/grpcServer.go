package main

import (
	"context"
	"example.com/xingw/protoapi"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"math/rand"
	"net"
	"time"
)

var MIN, MAX = 0, 100

func myRandInt(min, max int) int {
	return rand.Intn(max-min) + min
}

func myRandString(length int64) string {
	str := ""
	startChar := "!"
	var i int64 = 1
	for {
		if i == length {
			break
		}
		c := myRandInt(0, 94)
		newChar := string(startChar[0] + byte(c))
		str += newChar
		i++
	}
	return str
}

type RandomServer struct {
	protoapi.UnimplementedRandomServer
}

/*
	type RandomServer interface {
		GetDate(context.Context, *RequestDateTime) (*DateTime, error)
		GetRandom(context.Context, *RandomParams) (*RandomInt, error)
		GetRandomPass(context.Context, *RequestPass) (*RandomPass, error)
		mustEmbedUnimplementedRandomServer()
	}
 */

func (RandomServer) GetDate(ctx context.Context, r *protoapi.RequestDateTime) (*protoapi.DateTime, error) {
	t := time.Now()
	resp := &protoapi.DateTime{
		Value: t.String(),
	}
	return resp, nil
}

func (RandomServer) GetRandom(ctx context.Context, r *protoapi.RandomParams) (*protoapi.RandomInt, error)  {
	rand.Seed(r.GetSeed())
	place := r.GetPlace()
	temp := myRandInt(MIN, MAX)
	for {
		place--
		if place <= 0 {
			break
		}
		temp = myRandInt(MIN, MAX)
	}
	resp := &protoapi.RandomInt{
		Value: int64(temp),
	}
	return resp, nil
}

func (RandomServer) GetRandomPass(ctx context.Context, r *protoapi.RequestPass) (*protoapi.RandomPass, error) {
	rand.Seed(r.GetSeed())
	pswd := myRandString(r.GetLength())
	resp := &protoapi.RandomPass{
		Password: pswd,
	}
	return resp, nil
}

var PORT = ":8080"

func main() {
	server := grpc.NewServer()
	//var randomServer RandomServer
	protoapi.RegisterRandomServer(server, RandomServer{})

	reflection.Register(server)

	listener, err := net.Listen("tcp", PORT)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Serving request...")
	server.Serve(listener)
}
