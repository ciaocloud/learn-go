package main

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"time"
)

type Entry struct {
	Name	string
	Surname	string
	Tel	string
	LastAccess	string
}

type PhoneBook []Entry

var CSVFILE = "./data.csv"

var data = PhoneBook{}
var index map[string]int

func readCSVFile(filepath string) error {
	_, err := os.Stat(filepath)
	if err != nil {
		return err
	}
	f, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer f.Close()

	lines, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return err
	}
	for _, line := range lines {
		temp := Entry{
			Name:	line[0],
			Surname: line[1],
			Tel: line[2],
			LastAccess: line[3],
		}
		data = append(data, temp)
	}
	return nil
}

func saveCSVFile(filepath string) error {
	f, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	for _, row := range data {
		temp := []string{row.Name, row.Surname, row.Tel, row.LastAccess}
		_ = w.Write(temp)
	}
	w.Flush()
	return nil
}

func createIndex() error {
	index = make(map[string]int)
	for i, record := range data {
		key := record.Tel
		index[key] = i
	}
	return nil
}

func initS(N, S, T string) *Entry {
	if T == "" || S == "" {
		return nil
	}
	LastAccess := strconv.FormatInt(time.Now().Unix(), 10)
	return &Entry{N, S, T, LastAccess}
}

func insert(pS *Entry) error {
	_, ok := index[(*pS).Tel]
	if ok {
		return fmt.Errorf("%s already exists", pS.Tel)
	}
	*&pS.LastAccess = strconv.FormatInt(time.Now().Unix(), 10)
	data = append(data, *pS)
	_ = createIndex()
	err := saveCSVFile(CSVFILE)
	if err != nil {
		return err
	}
	return nil
}

func deleteEntry(key string) error {
	i, ok := index[key]
	if !ok {
		return fmt.Errorf("%s cannot be found!", key)
	}
	data = append(data[:i], data[i+1:]...)
	delete(index, key)
	err := saveCSVFile(CSVFILE)
	if err != nil {
		return err
	}
	return nil
}

func search(key string) *Entry {
	i, ok := index[key]
	if !ok {
		return nil
	}
	data[i].LastAccess = strconv.FormatInt(time.Now().Unix(), 10)
	return &data[i]
}

func list() string {
	var str string
	for _, k := range data {
		str = str + k.Name + " " + k.Surname + " " + k.Tel + "\n"
	}
	return str
}

func matchTel(s string) bool {
	t := []byte(s)
	re := regexp.MustCompile(`\d+$`)
	return re.Match(t)
}

func main() {
	err := readCSVFile(CSVFILE)
	if err != nil {
		fmt.Println(err)
		return
	}
	err = createIndex()
	if err != nil {
		fmt.Println("Error create index.")
		return
	}
	mux := http.NewServeMux()
	s := http.Server{
		Addr: PORT,
		Handler: mux,
		IdleTimeout: 10 * time.Second,
		ReadTimeout: time.Second,
		WriteTimeout: time.Second,
	}

	mux.Handle("/list", http.HandlerFunc(listHander))
	mux.Handle("/insert", http.HandlerFunc(insertHandler))
	mux.Handle("/insert/", http.HandlerFunc(insertHandler))
	mux.Handle("/search", http.HandlerFunc(searchHandler))
	mux.Handle("/search/", http.HandlerFunc(searchHandler))
	mux.Handle("/delete/", http.HandlerFunc(deleteHandler))
	mux.Handle("/status", http.HandlerFunc(statusHandler))
	mux.Handle("/", http.HandlerFunc(defaultHandler))

	fmt.Println("Ready to serve at", PORT)
	err = s.ListenAndServe()
	if err != nil {
		fmt.Println(err)
		return
	}
}