package rest_db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"

	_ "github.com/lib/pq"
)

type User struct {
	ID	int
	Username	string
	Password	string
	LastLogin	int64
	Admin	int
	Active	int
}

var EmptyUser User

// deserialization
func (p *User) FromJson(r io.Reader) error {
	decoder := json.NewDecoder(r)
	return decoder.Decode(p)
}

// serialization
func (p *User) ToJson(w io.Writer) error {
	encoder := json.NewEncoder(w)
	return encoder.Encode(p)
}

var (
	Hostname = "localhost"
	Port = 5432
	Username = "wx"
	Password = "pswd"
	Database = "restapi"
)

func ConnectPostgres() *sql.DB {
	conn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		Hostname, Port, Username, Password, Database)
	db, err := sql.Open("postgres", conn)
	if err != nil {
		log.Println(err)
		return nil
	}
	return db
}

func DeleteUser(id int) bool {
	db := ConnectPostgres()
	if db == nil {
		log.Println("Cannot connect to PostgresSQL!")
		db.Close()
		return false
	}
	defer db.Close()
	user := FindUserOnID(id)
	if user == EmptyUser {
		log.Println("User", id, "does not exist.")
		return false
	}
	query := "DELETE FROM users WHERE ID = $1"
	stmt, err := db.Prepare(query)
	if err != nil {
		log.Println("DeleteUser:", err)
		return false
	}
	_, err = stmt.Exec(id)
	if err != nil {
		log.Println("DeleteUser:", err)
		return false
	}
	return true
}

func InsertUser(u User) bool {
	db := ConnectPostgres()
	if db == nil {
		log.Println("Cannot connect to PostgresSQL!")
		db.Close()
		return false
	}
	defer db.Close()
	if IsUserValid(u) {
		log.Println("User", u.Username, "already exists!")
		return false
	}
	query := "INSERT INTO users(Username, Password, LastLogin, Admin, Active) values($1, $2, $3, $4, $5)"
	stmt, err := db.Prepare(query)
	if err != nil {
		log.Println("InsertUser:", err)
		return false
	}
	stmt.Exec(u.Username, u.Password, u.LastLogin, u.Admin, u.Active)
	return true
}

func listUsersOnQuery(query string) []User {
	listedUsers := []User{}
	db := ConnectPostgres()
	if db == nil {
		log.Println("Cannot connect to PostgresSQL!")
		db.Close()
		return listedUsers
	}
	defer db.Close()
	rows, err := db.Query(query)
	if err != nil {
		log.Println(err)
		return listedUsers
	}
	var c1 int
	var c2, c3 string
	var c4 int64
	var c5, c6 int
	for rows.Next() {
		err = rows.Scan(&c1, &c2, &c3, &c4, &c5, &c6)
		temp := User{c1, c2, c3, c4, c5, c6}
		listedUsers = append(listedUsers, temp)
	}
	return listedUsers
}

func ListAllUsers() []User {
	query := "SELECT * FROM users \n"
	allUsers := listUsersOnQuery(query)
	log.Println("AllUsers:", allUsers)
	return allUsers
}

func ListLogged() []User {
	query := "SELECT * FROM users WHERE active = 1\n"
	loggedUsers := listUsersOnQuery(query)
	log.Println("LoggedUsers:", loggedUsers)
	return loggedUsers
}

func searchUser(query string, val interface{}) User {
	u := User{}
	db := ConnectPostgres()
	if db == nil {
		log.Println("Cannot connect to PostgresSQL!")
		db.Close()
		return u
	}
	defer db.Close()
	rows, err := db.Query(query, val)
	defer rows.Close()
	if err != nil {
		log.Println(err)
		return u
	}
	var c1 int
	var c2, c3 string
	var c4 int64
	var c5, c6 int
	for rows.Next() {
		err = rows.Scan(&c1, &c2, &c3, &c4, &c5, &c6)
		u = User{c1, c2, c3, c4, c5, c6}
		log.Println("Found user:", u)
		//break
	}
	return u
}

func FindUserOnID(ID int) User {
	query := "SELECT * FROM users where ID = $1\n"
	return searchUser(query, ID)
}

func FindUserOnUsername(username string) User {
	query := "SELECT * FROM users where Username = $1 \n"
	return searchUser(query, username)
}

func IsUserAdmin(u User) bool {
	temp := FindUserOnUsername(u.Username)
	if temp == EmptyUser {
		return false
	}
	if u.Username == temp.Username && u.Password == temp.Password && temp.Admin == 1 {
		return true
	}
	return false
}

func IsUserValid(u User) bool {
	temp := FindUserOnUsername(u.Username)
	if temp == EmptyUser {
		return false
	}
	if u.Username == temp.Username && u.Password == temp.Password {
		return true
	}
	return false
}

func UpdateUser(u User) bool {
	log.Println("Update user:", u)
	db := ConnectPostgres()
	if db == nil {
		log.Println("Cannot connect to PostgresSQL!")
		db.Close()
		return false
	}
	defer db.Close()

	query := "UPDATE users SET Username=$1, Password=$2, Admin=$3, Active=$4 WHERE ID = $5"
	stmt, err := db.Prepare(query)
	if err != nil {
		log.Println("UpdateUser:", err)
		return false
	}
	result, err := stmt.Exec(u.Username, u.Password, u.Admin, u.Active, u.ID)
	if err != nil {
		log.Println("UpdateUser failed:", err)
		return false
	}
	num_affected, err := result.RowsAffected()
	if err != nil {
		log.Println("RowsAffected() failed:", err)
		return false
	}
	log.Println("Rows affected:", num_affected)
	return true
}