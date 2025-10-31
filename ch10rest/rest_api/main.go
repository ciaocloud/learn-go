package main

import (
	"github.com/gorilla/mux"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

var rMux = mux.NewRouter()
var PORT = ":1234"

func main() {
	s := http.Server{
		Addr:              PORT,
		Handler:           rMux,
		TLSConfig:         nil,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 0,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       10 * time.Second,
		MaxHeaderBytes:    0,
		TLSNextProto:      nil,
		ConnState:         nil,
		ErrorLog:          nil,
		BaseContext:       nil,
		ConnContext:       nil,
	}
	rMux.NotFoundHandler = http.HandlerFunc(DefaultHandler)
	rMux.MethodNotAllowedHandler = notAllowedHandler{}

	rMux.HandleFunc("/time", TimeHandler)

	getMux := rMux.Methods(http.MethodGet).Subrouter()	// define a subrouter for the GET method along with the supported endpoints
	getMux.HandleFunc("/getall", GetAllHandler)
	getMux.HandleFunc("/getid/{username}", GetIDHandler)
	getMux.HandleFunc("/logged", LoggedUsersHandler)
	getMux.HandleFunc("/username/{id:[0-9]+}", GetUserDataHandler)

	putMux := rMux.Methods(http.MethodPut).Subrouter()
	putMux.HandleFunc("/update", UpdateHandler)

	postMux := rMux.Methods(http.MethodPost).Subrouter()
	postMux.HandleFunc("/add", AddHandler)
	postMux.HandleFunc("/login", LoginHandler)
	postMux.HandleFunc("/logout", LogoutHandler)

	deleteMux := rMux.Methods(http.MethodDelete).Subrouter()
	deleteMux.HandleFunc("/username/{id:[0-9]+}", DeleteHandler)

	go func() {
		log.Println("Listening to", PORT)
		err := s.ListenAndServe()
		if err != nil {
			log.Printf("Error starting serving: %s\n", err)
			return
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)
	sig := <-sigChan
	log.Println("Quitting after signal:", sig)
	time.Sleep(5 * time.Second)
	s.Shutdown(nil)
}