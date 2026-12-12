package main

import (
	"errors"
	"fmt"
)

func errorsIsAsExample() {
	// errors.Is example
	err := getEmployee()

	if errors.Is(err, ErrNotFound) {
		fmt.Println("Employee missing")
	}

	// errors.As example
	customErr := findEmployee(-1)

	var employeeErr EmployeeError

	if errors.As(customErr, &employeeErr) {
		fmt.Println("Custom error detected")
		fmt.Println("Employee ID:", employeeErr.EmployeeID)
		fmt.Println("Message:", employeeErr.Message)
	}
}