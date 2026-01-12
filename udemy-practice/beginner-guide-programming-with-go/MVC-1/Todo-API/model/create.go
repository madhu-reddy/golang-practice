package model

import "fmt"

// CreateTodo inserts a row into the TODO table
func CreateTodo() error {
	if con == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	insertQ, err := con.Exec("INSERT INTO TODO(name, todo) VALUES(?, ?)", "Mohan", "Howareyou")
	if err != nil {
		return fmt.Errorf("failed to insert row: %v", err)
	}

	rowsAffected, _ := insertQ.RowsAffected()
	fmt.Printf("Rows affected: %d\n", rowsAffected)

	return nil
}
