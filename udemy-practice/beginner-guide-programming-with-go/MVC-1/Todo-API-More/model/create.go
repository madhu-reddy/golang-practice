package model

import "fmt"

// CreateTodo inserts a row into the TODO table
func CreateTodo(name, todo string) error {
	if con == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	insertQ, err := con.Exec("INSERT INTO TODO(name, todo) VALUES(?, ?)", name, todo)

	if err != nil {
		return fmt.Errorf("failed to insert row: %v", err)
	}

	rowsAffected, _ := insertQ.RowsAffected()
	fmt.Printf("Rows affected: %d\n", rowsAffected)

	return nil
}

func DeleteTodo(name string) error {
	if con == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	insertQ, err := con.Exec("DELETE FROM TODO WHERE name=?", name)

	if err != nil {
		fmt.Println(err)
		return err
	}
	rowsAffected, _ := insertQ.RowsAffected()
	fmt.Printf("Rows affected: %d\n", rowsAffected)
	return nil
}
