package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: %s URL\n", filepath.Base(os.Args[0]))
		return
	}
	//URL := os.Args[1]
	//data, err := http.Get(URL)
	//if err != nil {
	//	fmt.Println(err)
	//	return
	//}
	//_, err = io.Copy(os.Stdout, data.Body)
	//if err != nil {
	//	fmt.Println(err)
	//	return
	//}
	//data.Body.Close()

	URL, err := url.Parse(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	request, err := http.NewRequest(http.MethodGet, URL.String(), nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	c := &http.Client{Timeout: 15*time.Second}
	resp, err := c.Do(request)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("status code:", resp.Status)
	header, _ := httputil.DumpResponse(resp, false)
	fmt.Println(string(header))

	contentType := resp.Header.Get("Content-Type")
	charSet := strings.Split(contentType, "charset=")
	if len(charSet) > 1 {
		fmt.Println("Character set:", charSet[1])
	}
	if resp.ContentLength == -1 {
		fmt.Println("ContentLength unknown!")
	} else {
		fmt.Println("ContentLength:", resp.ContentLength)
	}
	length := 0
	var buf [1024]byte
	r := resp.Body
	for {
		n, err := r.Read(buf[0:])
		if err != nil {
			fmt.Println(err)
			break
		}
		length += n
	}
	fmt.Println("Response data length:", length)
}
