package main

import (
	"context"
	"example.com/xingw/protoapi"
	"fmt"
	"google.golang.org/grpc"
	"math/rand"
	"time"
)

/*
type RandomClient interface {
	GetDate(ctx context.Context, in *RequestDateTime, opts ...grpc.CallOption) (*DateTime, error)
	GetRandom(ctx context.Context, in *RandomParams, opts ...grpc.CallOption) (*RandomInt, error)
	GetRandomPass(ctx context.Context, in *RequestPass, opts ...grpc.CallOption) (*RandomPass, error)
}
 */

func WhateverClientGetDate(ctx context.Context, c protoapi.RandomClient) (*protoapi.DateTime, error) {
	req := &protoapi.RequestDateTime{
		Value: "DATE TIME REQUEST",
	}
	return c.GetDate(ctx, req)
}

func WhateverClientGetRandom(ctx context.Context, c protoapi.RandomClient, seed int64, place int64) (*protoapi.RandomInt, error) {
	req := &protoapi.RandomParams{
		Seed: seed,
		Place: place,
	}
	return c.GetRandom(ctx, req)
}

func WhateverClientGetPass(ctx context.Context, c protoapi.RandomClient, seed, length int64) (*protoapi.RandomPass, error) {
	req := &protoapi.RequestPass{
		Seed: seed,
		Length: length,
	}
	return c.GetRandomPass(ctx, req)
}

var PORT = ":8080"

func main() {
	conn, err := grpc.Dial(PORT, grpc.WithInsecure())
	if err != nil {
		fmt.Println("Dial error:", err)
		return
	}
	client := protoapi.NewRandomClient(conn)
	dt, err := WhateverClientGetDate(context.Background(), client)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Server DateTime:", dt.Value)

	rand.Seed(time.Now().Unix())
	seed := int64(rand.Intn(100))

	length := int64(rand.Intn(30))
	pswd, err := WhateverClientGetPass(context.Background(), client, seed, length)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Random password:", pswd.Password)

	place := int64(rand.Intn(100))
	n1, err := WhateverClientGetRandom(context.Background(), client, seed, place)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("1st Random number:", n1.Value)
	n2, err := WhateverClientGetRandom(context.Background(), client, seed, place-1)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("2nd Random number:", n2.Value)
}

