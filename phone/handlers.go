package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

const PORT = ":1234"

func defaultHandler(w http.ResponseWriter, r *http.Request)  {
	log.Println("Serving", r.URL.Path, "from", r.Host, "with default handler")
	w.WriteHeader(http.StatusOK)
	Body := "Thanks for visiting!\n"
	fmt.Fprintf(w, "%s", Body)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	str := strings.Split(r.URL.Path, "/")
	fmt.Println("Delete Path:", str)
	if len(str) < 3 {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "Delete Not found:" + r.URL.Path)
		return
	}
	log.Println("Serving", r.URL.Path, "from", r.Host, "with delete handler")
	tel := str[2]
	err := deleteEntry(tel)
	if err != nil {
		fmt.Println(err)
		Body := err.Error() + "\n"
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "%s", Body)
		return
	}
	Body := tel + " deleted!\n"
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "%s", Body)
}

func listHander(w http.ResponseWriter, r *http.Request) {
	log.Println("Serving", r.URL.Path, "from", r.Host, "with list handler")
	w.WriteHeader(http.StatusOK)
	Body := list()
	fmt.Fprintf(w, "%s", Body)
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Serving", r.URL.Path, "from", r.Host, "with status handler")
	w.WriteHeader(http.StatusOK)
	Body := fmt.Sprintf("Total entries: %d\n", len(data))
	fmt.Fprintf(w, "%s", Body)
}

func insertHandler(w http.ResponseWriter, r *http.Request) {
	str := strings.Split(r.URL.Path, "/")
	fmt.Println("Path:", str)
	if len(str) < 5 {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintln(w, "Not enough args:" + r.URL.Path)
		return
	}
	name, surname, tel := str[2], str[3], str[4]
	t := strings.ReplaceAll(tel, "-", "")
	if !matchTel(t) {
		fmt.Println("Tel #", tel, "not valid!")
		return
	}
	temp := &Entry{Name: name, Surname: surname, Tel: t}
	err := insert(temp)
	if err != nil {
		w.WriteHeader(http.StatusNotModified)
		Body := "Failed to add record\n"
		fmt.Fprintf(w, "%s", Body)
	} else {
		log.Println("Serving", r.URL.Path, "from", r.Host, "with insert handler")
		w.WriteHeader(http.StatusOK)
		Body := "New record successfully added\n"
		fmt.Fprintf(w, "%s", Body)
	}
	log.Println("Serving", r.URL.Path, "from", r.Host, "with insert handler")
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	str := strings.Split(r.URL.Path, "/")
	fmt.Println("Path:", str)
	if len(str) < 3 {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintln(w, "Not found:" + r.URL.Path)
		return
	}
	var Body string
	tel := str[2]
	t := search(tel)
	if t == nil {
		w.WriteHeader(http.StatusNotFound)
		Body = "Cound not found" + tel + "\n"
	} else {
		w.WriteHeader(http.StatusOK)
		Body = t.Name + " " + t.Surname + " " + t.Tel + "\n"
	}
	fmt.Println("Serving", r.URL.Path, "from", r.Host, "with search handler")
	fmt.Fprintf(w, "%s", Body)
}