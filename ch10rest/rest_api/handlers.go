package main

import (
	"encoding/json"
	"example.com/xingw/rest_db"
	"fmt"
	"github.com/gorilla/mux"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
)

type User struct {
	ID			int		`json:"id"`
	Username	string	`json:"user"`
	Password	string	`json:"password"`
	LastLogin	int64	`json:"lastlogin"`
	Admin		int		`json:"admin"`
	Active		int		`json:"active"`
}

type notAllowedHandler struct {}

func (h notAllowedHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	MethodNotAllowedHandler(w, r)
}

func MethodNotAllowedHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Serving:", r.URL.Path, "from", r.Host, "with method", r.Method)
	w.WriteHeader(http.StatusNotFound)
	Body := "Method not allowed!\n"
	fmt.Fprintf(w, "%s", Body)
}

func DefaultHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("DefaultHandler Serving:", r.URL.Path, "from", r.Host, "with method", r.Method)
	w.WriteHeader(http.StatusNotFound)
	Body := r.URL.Path + " not supported. Thanks for visiting!\n"
	fmt.Fprintf(w, "%s", Body)
}

func TimeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("TimeHandler Serving:", r.URL.Path, "from", r.Host, "with method", r.Method)
	w.WriteHeader(http.StatusOK)
	t := time.Now().Format(time.RFC1123)
	Body := "current time is: " + t + "\n"
	fmt.Fprintf(w, "%s", Body)
}

func AddHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("AddHandler Serving:", r.URL.Path, "from", r.Host, "with method", r.Method)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	if len(data) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("No input")
		return
	}

	// Input should be an array of 2 users, 1st user issues the command, 2nd user to be added.
	var users = []rest_db.User{}
	err = json.Unmarshal(data, &users)
	if err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	log.Println(users)
	if !rest_db.IsUserAdmin(users[0]) {
		log.Println("Command issued by non-admin user:", users[0].Username)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if !rest_db.InsertUser(users[1]) {
		w.WriteHeader(http.StatusBadRequest)
	}
}

func DeleteHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("DeleteHandler Serving:", r.URL.Path, "from", r.Host, "with method", r.Method)

	id, ok := mux.Vars(r)["id"]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		log.Println("ID value not set!")
		return
	}
	var user = rest_db.User{}
	err := user.FromJson(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	if !rest_db.IsUserAdmin(user) {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("User", user.Username, "is not admin!")
		return
	}
	intID, err := strconv.Atoi(id)
	if err != nil {
		log.Println(err)
		return
	}
	temp := rest_db.FindUserOnID(intID)
	if temp.Username != "" {
		log.Println("About to delete:", temp)
		if rest_db.DeleteUser(intID) {
			w.WriteHeader(http.StatusOK)
			log.Println("User deleted:", id)
			return
		} else {
			w.WriteHeader(http.StatusNotFound)
			log.Println("User ID not found:", id)
		}
	}
	w.WriteHeader(http.StatusNotFound)
}

func GetAllHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GetAllHandler serving:", r.URL.Path, "from", r.Host)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	if len(data) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("No input")
		return
	}

	var user = rest_db.User{}
	err = json.Unmarshal(data, &user)
	if err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if !rest_db.IsUserAdmin(user) {
		log.Println("Command issued by non-admin user:", user.Username)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	e := json.NewEncoder(w)
	err = e.Encode(rest_db.ListAllUsers())
	if err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
}

func GetIDHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GetIDHandler serving:", r.URL.Path, "from", r.Host)
	username, ok := mux.Vars(r)["username"]
	if !ok {
		log.Println("ID value not set!")
		w.WriteHeader(http.StatusNotFound)
		return
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		log.Println(err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var user = rest_db.User{}
	err = json.Unmarshal(data, &user)
	if err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	log.Println("Input user:", user)
	if !rest_db.IsUserAdmin(user) {
		log.Println("User", user.Username, "not admin!")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	temp := rest_db.FindUserOnUsername(username)
	if temp.ID != 0 {
		err := temp.ToJson(w)
		if err != nil {
			log.Println(err)
			w.WriteHeader(http.StatusBadRequest)
		}
	} else {
		log.Println("User " + user.Username + " not found!")
		w.WriteHeader(http.StatusNotFound)
	}
}

func GetUserDataHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GetUserDataHandler serving:", r.URL.Path, "from", r.Host)
	id, ok := mux.Vars(r)["id"]
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("ID value not set!")
		return
	}
	intID, err := strconv.Atoi(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	temp := rest_db.FindUserOnID(intID)
	if temp.ID != 0 {
		err = temp.ToJson(w)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Println(err)
		} else {
			w.WriteHeader(http.StatusOK)
			log.Println(temp)
		}
	} else {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("User not found:", id)
	}

}

func UpdateHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("UpdateHandler serving:", r.URL.Path, "from", r.Host)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("No input!")
		return
	}
	var users = []rest_db.User{}
	err = json.Unmarshal(data, &users)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	if !rest_db.IsUserAdmin(users[0]) {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("Command issued by non-admin user:", users[0].Username)
		return
	}
	log.Println(users)
	temp := rest_db.FindUserOnUsername(users[1].Username)
	temp.Username = users[1].Username
	temp.Password = users[1].Password
	temp.Admin = users[1].Admin
	if ok := rest_db.UpdateUser(temp); !ok {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("Update failed:", temp)
		return
	}
	w.WriteHeader(http.StatusOK)
	log.Println("Update success:", temp)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("LogginHandler serving:", r.URL.Path, "from", r.Host)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	if len(data) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("No input!")
		return
	}
	var user = rest_db.User{}
	err = json.Unmarshal(data, &user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	log.Println("Input user:", user)
	if !rest_db.IsUserValid(user) {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("User", user.Username, "not valid!")
		return
	}
	temp := rest_db.FindUserOnUsername(user.Username)
	log.Println("Logging in:", temp)

	temp.LastLogin = time.Now().Unix()
	temp.Active = 1
	if ok := rest_db.UpdateUser(temp); ok {
		w.WriteHeader(http.StatusOK)
		log.Println("User logged in:", temp)
	} else {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("Log in failed:", temp)
	}
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("LogoutHandler serving:", r.URL.Path, "from", r.Host)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	if len(data) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("No input!")
		return
	}
	var user = rest_db.User{}
	err = json.Unmarshal(data, &user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	log.Println("Input user:", user)
	if !rest_db.IsUserValid(user) {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("User", user.Username, "not valid!")
		return
	}
	temp := rest_db.FindUserOnUsername(user.Username)
	log.Println("Logging out:", temp)
	temp.Active = 0
	if rest_db.UpdateUser(temp) {
		w.WriteHeader(http.StatusOK)
		log.Println("User logged out:", temp)
	} else {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("Logout failed:", temp)
	}
}

func LoggedUsersHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("LoggedUsersHandler serving:", r.URL.Path, "from", r.Host)
	var user = rest_db.User{}
	err := user.FromJson(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	if ok := rest_db.IsUserValid(user); !ok {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("User", user.Username, "not valid!")
		return
	}
	loggedUsersSlice := rest_db.ListLogged()
	err = json.NewEncoder(w).Encode(loggedUsersSlice)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
}
