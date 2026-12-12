package main

import (
	"fmt"
)

type EmployeeError struct {
	EmployeeID int
	Message    string
}

func (e EmployeeError) Error() string {
	return fmt.Sprintf(
		"Employee ID %d: %s",
		e.EmployeeID,
		e.Message,
	)
}

func findEmployee(id int) error {
	if id <= 0 {
		return EmployeeError{
			EmployeeID: id,
			Message:    "invalid employee ID",
		}
	}

	return nil
}

func customErrorExample() {
	err := findEmployee(-1)

	if err != nil {
		fmt.Println("Error:", err)
	}
}