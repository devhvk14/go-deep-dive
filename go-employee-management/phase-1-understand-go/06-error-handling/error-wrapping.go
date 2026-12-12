package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func getEmployee() error {
	return fmt.Errorf("GetEmployee failed: %w", ErrNotFound)
}

func errorWrappingExample() {
	err := getEmployee()

	if err != nil {
		fmt.Println("Error:", err)
	}
}