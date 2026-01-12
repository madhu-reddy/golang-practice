package model

import (
	"database/sql"
	"fmt"
	"log"
)

var con *sql.DB

func Connect() *sql.DB {
	db, err := sql.Open("mysql", "root:welcome123@tcp(localhost:3306)/testmadhu")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected to the database")

	con = db
	return db
}
