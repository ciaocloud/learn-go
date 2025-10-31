package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type User struct {
	Username	string	`json:"user"`
	Password	string	`json:"password"`
}

var user User	// global variable contains data of the service
var PORT = ":1234"
var DICT = make(map[string]string)

func defaultHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Serving:", r.URL.Path, "from", r.Host, r.Method)
	w.WriteHeader(http.StatusNotFound)
	Body := "Thanks for visiting!\n"
	fmt.Fprintf(w, "%s", Body)
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Serving:", r.URL.Path, "from", r.Host, r.Method)
	t := time.Now().Format(time.RFC1123)
	Body := "Current time is: " + t + "\n"
	fmt.Fprintf(w, "%s", Body)
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Serving:", r.URL.Path, "from", r.Host, r.Method)
	if r.Method != http.MethodPost {
		http.Error(w, "Error:", http.StatusMethodNotAllowed)
		fmt.Fprintf(w, "%s\n", "Method " + r.Method + " not allowed!")
		return
	}
	data, err := io.ReadAll(r.Body) //  ([]byte, error)
	if err != nil {
		http.Error(w, "ReadAll Error:", http.StatusBadRequest)
		return
	}
	err = json.Unmarshal(data, &user)
	if err != nil {
		log.Println(err)
		http.Error(w, "Unmashall Error:", http.StatusBadRequest)
		return
	}
	fmt.Println(user)
	if user.Username == "" {
		http.Error(w, "Error:", http.StatusBadRequest)
		return
	}
	DICT[user.Username] = user.Password
	log.Println(DICT)
	w.WriteHeader(http.StatusOK)
}

func getHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Serving:", r.URL.Path, "from", r.Host, r.Method)
	if r.Method != http.MethodGet {
		http.Error(w, "Error:", http.StatusMethodNotAllowed)
		fmt.Fprintf(w, "%s\n", "Method " + r.Method + " not allowed!")
		return
	}
	data, err := io.ReadAll(r.Body) //  ([]byte, error)
	if err != nil {
		http.Error(w, "ReadAll Error:", http.StatusBadRequest)
		return
	}
	err = json.Unmarshal(data, &user)
	if err != nil {
		log.Println(err)
		http.Error(w, "Unmashall Error:", http.StatusBadRequest)
		return
	}
	fmt.Println(user)

	_, ok := DICT[user.Username]
	if ok && user.Username != "" {
		log.Println("Found")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "%s\n", data)
	} else {
		log.Println("Not found...")
		w.WriteHeader(http.StatusNotFound)
		http.Error(w, "Get resource not found", http.StatusNotFound)
	}
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Serving:", r.URL.Path, "from", r.Host, r.Method)
	if r.Method != http.MethodDelete {
		http.Error(w, "Error:", http.StatusMethodNotAllowed)
		fmt.Fprintf(w, "%s\n", "Method " + r.Method + " not allowed!")
		return
	}
	data, err := io.ReadAll(r.Body) //  ([]byte, error)
	if err != nil {
		http.Error(w, "ReadAll Error:", http.StatusBadRequest)
		return
	}
	err = json.Unmarshal(data, &user)
	if err != nil {
		log.Println(err)
		http.Error(w, "Unmashall Error:", http.StatusBadRequest)
		return
	}
	fmt.Println(user)
	pswd, ok := DICT[user.Username]
	if ok && user.Username != "" {
		if user.Password == pswd {
			delete(DICT, user.Username)
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "%s\n", data)
			log.Println(DICT)
		}
	} else {
		log.Println("Not found...")
		w.WriteHeader(http.StatusNotFound)
		http.Error(w, "Delete resource not found", http.StatusNotFound)
	}
	log.Println("After:", DICT)
}

func main() {
	if len(os.Args) != 1 {
		PORT = ":" + os.Args[1]
	}
	mux := http.NewServeMux()
	s := &http.Server{
		Addr: PORT,
		Handler: mux,
		IdleTimeout: 10 * time.Second,
		ReadTimeout: time.Second,
		WriteTimeout: time.Second,
	}
	mux.Handle("/time", http.HandlerFunc(timeHandler))
	mux.Handle("/add", http.HandlerFunc(addHandler))
	mux.Handle("/get", http.HandlerFunc(getHandler))
	mux.Handle("/delete", http.HandlerFunc(deleteHandler))
	mux.Handle("/", http.HandlerFunc(defaultHandler))

	fmt.Println("Ready to serve at", PORT)
	err := s.ListenAndServe()
	if err != nil {
		fmt.Println(err)
		return
	}
}
