package main

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	_ "github.com/lib/pq"
)

func main() {
	args := os.Args
	if len(args) != 6 {
		fmt.Println("Provide: hostname, port, username, password, db")
	}

	host := args[1]
	port, err := strconv.Atoi(args[2])
	if err != nil {
		fmt.Println("Not a valid port number", err)
		return
	}
	user := args[3]
	pswd := args[4]
	dbname := args[5]

	// connection string
	conn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pswd, dbname)

	// open PostgreSQL db
	db, err := sql.Open("postgres", conn)
	if err != nil {
		fmt.Println("Open():", err)
		return
	}
	defer db.Close()

	// Get all databases
	rows, err := db.Query(`SELECT "datname" FROM "pg_database" WHERE datistemplate = false`) // rows is a cursor
	if err != nil {
		fmt.Println("Query", err)
		return
	}

	for rows.Next() {
		var name string
		err = rows.Scan(&name)
		defer rows.Close()
		if err != nil {
			fmt.Println("Scan", err)
			return
		}
		fmt.Println("*", name)
	}

	query := `SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' ORDER BY table_name`
	rows, err = db.Query(query)
	if err != nil {
		fmt.Println("Query", err)
		return
	}

	for rows.Next() {
		var name string
		err = rows.Scan(&name)
		if err != nil {
			fmt.Println("Scan", err)
			return
		}
		fmt.Println("+T", name)
	}
	defer rows.Close()
}