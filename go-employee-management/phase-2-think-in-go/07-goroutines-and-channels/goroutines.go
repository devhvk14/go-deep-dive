package main

import (
	"fmt"
	// "go/types"
	"reflect"
	"sync"
)

func sayHello(wg *sync.WaitGroup, id int) {
	defer wg.Done()

	fmt.Println("Hello from goroutine", id)
}

func mainGoroutineExample() {
	var wg sync.WaitGroup
	fmt.Println(reflect.TypeOf(wg))

	for i := 1; i <= 5; i++ {

		go sayHello(&wg, i)
		wg.Add(1)
	}

	wg.Wait()

	fmt.Println("All goroutines finished")
}
