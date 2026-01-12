package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func checkError(e error) {
	if e != nil {
		log.Fatalln(e)
	}
}

type Data struct {
	id   int
	name string
}

func main() {
	DBUser := "root"
	DBPassword := "welcome123"
	DBName := "learning"
	connectionString := fmt.Sprintf("%v:%v@tcp(localhost:3306)/%v", DBUser, DBPassword, DBName)
	db, err := sql.Open("mysql", connectionString)
	checkError(err)
	defer db.Close()

	result, err := db.Exec("insert into data values(4, 'xyz')")
	checkError(err)
	RowsAffected, err := result.RowsAffected()
	fmt.Println("rowsAffected", RowsAffected)
	checkError(err)

	rows, err := db.Query("SELECT * from data")
	checkError(err)

	for rows.Next() {
		var data Data
		err := rows.Scan(&data.id, &data.name)
		checkError(err)
		fmt.Println(data)
	}
}
