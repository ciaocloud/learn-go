package main

import (
	"awesomeProject/toy-rpc/starter-kit/common"
	"fmt"
	"net/rpc"
)

func main() {
	//client, _ := rpc.DialHTTP("tcp", "127.0.0.1"+common.PORT)
	client, _ := rpc.Dial("tcp", "127.0.0.1"+common.PORT)
	//client, _ := jsonrpc.Dial("tcp", "127.0.0.1"+common.PORT)

	var gou common.Student

	svcMethodName := "College.Get"
	id := 1
	if err := client.Call(svcMethodName, id, &gou); err != nil {
		fmt.Printf("%s with ID=%d Error: %s\n", svcMethodName, id, err)
	} else {
		fmt.Printf("Success! student %s found with ID=%d\n", gou.FirstNAME + " " + gou.LastName, id)
	}

	svcMethodName = "College.Add"
	student := common.Student{
		ID: 1,
		FirstNAME: "xiaogou",
		LastName: "wang",
	}
	if err := client.Call(svcMethodName, student, &gou); err!= nil {
		fmt.Printf("%s Error: %s", svcMethodName, err)
	} else {
		fmt.Printf("Success! student %s created with ID=%d\n", gou.FirstNAME + " " + gou.LastName, gou.ID)
	}
}
