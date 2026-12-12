package main

import (
	"errors"
	"fmt"
)

func getEmployeeName(id int) (string, error) {
	if id <= 0 {
		return "", errors.New("invalid employee ID")
	}

	return "Yash", nil
}

func errorPropagationExample() {
	name, err := getEmployeeName(-1)

	if err != nil {
		fmt.Println("Failed to get employee:", err)
		return
	}

	fmt.Println("Employee:", name)
}