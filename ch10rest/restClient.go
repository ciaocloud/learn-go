package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type User struct {
	Username	string	`json:"user"`
	Password	string	`json:"password"`
}

var u1 = User{"admin", "adminpswd"}
var u2 = User{"wx", "pass"}
var u3 = User{"", "pa"}

const (
	addEndPoint = "/add"
	getEndPoint = "/get"
	deleteEndPoint = "/delete"
	timeEndPoint = "/time"
	defaultEndPoint = "/"
)

func deleteRequest(server string, user User) int {
	b, _ := json.Marshal(user) // []byte, error
	reader := bytes.NewReader(b)
	req, err := http.NewRequest("DELETE", server + addEndPoint, reader)
	if err != nil {
		fmt.Println("Error in request:", err)
		return http.StatusInternalServerError
	}
	req.Header.Set("Content-Type", "application/json")
	c := &http.Client{
		Timeout: 15 * time.Second,
	}
	resp, err := c.Do(req)
	defer resp.Body.Close()

	if err != nil {
		fmt.Println("Error:", err)
	}
	if resp == nil {
		return http.StatusNotFound
	}
	b, err = io.ReadAll(resp.Body)
	fmt.Println("/delete returned:", string(b))
	if err != nil {
		fmt.Println("Error:", err)
	}
	return resp.StatusCode
}

func getRequest(server string, user User) int {
	b, _ := json.Marshal(user)
	reader := bytes.NewReader(b)
	req, err := http.NewRequest("GET", server+getEndPoint, reader)
	if err != nil {
		fmt.Println("Error in request:", err)
		return http.StatusInternalServerError
	}
	req.Header.Set("Content-Type", "application/json")

	c := &http.Client{
		Timeout: 15 * time.Second,
	}
	resp, err := c.Do(req)
	defer resp.Body.Close()

	if err != nil {
		fmt.Println("Error:", err)
	}
	if resp == nil {
		return http.StatusNotFound
	}
	b, err = io.ReadAll(resp.Body)
	fmt.Println("/get returned:", string(b))
	if err != nil {
		fmt.Println("Error:", err)
	}
	return resp.StatusCode
}

func addRequest(server string, user User) int {
	b, _ := json.Marshal(user)
	reader := bytes.NewReader(b)
	req, err := http.NewRequest("POST", server + addEndPoint, reader)
	if err != nil {
		fmt.Println("Error in request:", err)
		return http.StatusInternalServerError
	}
	req.Header.Set("Content-Type", "application/json")

	c := &http.Client{
		Timeout: 15 * time.Second,
	}
	resp, err := c.Do(req)
	defer resp.Body.Close()

	if err != nil {
		fmt.Println("Error:", err)
	}
	if resp == nil {
		return http.StatusNotFound
	}
	b, err = io.ReadAll(resp.Body)
	fmt.Println("/add returned:", string(b))
	if err != nil {
		fmt.Println("Error:", err)
	}
	return resp.StatusCode
}

func timeRequest(server string) (int, string) {
	req, err := http.NewRequest("POST", server + timeEndPoint, nil)
	if err != nil {
		fmt.Println("Error in request:", err)
		return http.StatusInternalServerError, ""
	}
	//req.Header.Set("Content-Type", "application/json")
	c := &http.Client{
		Timeout: 15 * time.Second,
	}
	resp, err := c.Do(req)
	defer resp.Body.Close()

	if err != nil {
		fmt.Println("Error:", err)
	}
	if resp == nil {
		return http.StatusNotFound, ""
	}
	b, err := io.ReadAll(resp.Body)
	fmt.Println("/time returned:", string(b))
	if err != nil {
		fmt.Println("Error:", err)
	}
	return resp.StatusCode, string(b)
}

func slashRequest(server, URL string) (int, string) {
	req, err := http.NewRequest("POST", server + defaultEndPoint, nil)
	if err != nil {
		fmt.Println("Error in request:", err)
		return http.StatusInternalServerError, ""
	}
	//req.Header.Set("Content-Type", "application/json")
	c := &http.Client{
		Timeout: 15 * time.Second,
	}
	resp, err := c.Do(req)
	defer resp.Body.Close()

	if err != nil {
		fmt.Println("Error:", err)
	}
	if resp == nil {
		return http.StatusNotFound, ""
	}
	b, err := io.ReadAll(resp.Body)
	fmt.Println("/time returned:", string(b))
	if err != nil {
		fmt.Println("Error:", err)
	}
	return resp.StatusCode, string(b)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("args need server url")
		return
	}
	server := os.Args[1]
	users := []User{u1, u2, u3}

	fmt.Println("-----ADD")
	for i, u := range users {
		httpCode := addRequest(server, u)
		if httpCode != http.StatusOK {
			fmt.Println("Add u" + strconv.Itoa(i) + " return code:", httpCode)
		} else {
			fmt.Println("Add u" + strconv.Itoa(i) + " success:", u, httpCode)
		}
	}

	for j := 0; j < 2; j++ {
		fmt.Println("-----GET")
		for i, u := range users {
			httpCode := getRequest(server, u)
			if httpCode != http.StatusOK {
				fmt.Println("Get u"+ strconv.Itoa(i) + " return code:", httpCode)
			} else {
				fmt.Println("Get u" + strconv.Itoa(i) + " success:", u, httpCode)
			}
		}

		fmt.Println("-----DELETE")

		for i, u := range users {
			httpCode := deleteRequest(server, u)
			if httpCode != http.StatusOK {
				fmt.Println("Delete u"+ strconv.Itoa(i) +" return code:", httpCode)
			} else {
				fmt.Println("Delete u"+ strconv.Itoa(i) +" success:", u, httpCode)
			}
		}
	}

	fmt.Println("-----/time")
	for j := 0; j < 2; j++ {
		httpCode, t := timeRequest(server)
		fmt.Println("/time returned: ", httpCode, " ", t)
		time.Sleep(time.Second)
	}

	fmt.Println("-----/")
	httpCode, r := slashRequest(server, "/")
	fmt.Println("/ returned: ", httpCode, "with response:", r)

	fmt.Println("-----/what")
	httpCode, r = slashRequest(server, "/what")
	fmt.Println("/what returned: ", httpCode, "with response:", r)
}