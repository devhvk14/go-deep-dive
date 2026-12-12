package main

import (
	"errors"
	"fmt"
)

func basicErrorExample() {
	err := errors.New("something went wrong")

	fmt.Println("Error:", err)

	if err != nil {
		fmt.Println("An error occurred")
	}
}