package main

import (
	"fmt"
	"sync"
)

func anonymousGoroutineExample() {
	var wg sync.WaitGroup

	names := []string{"Yash", "Harsh", "Honey"}

	for _, name := range names {
		wg.Add(1)

		go func(n string) {
			defer wg.Done()
			fmt.Println("Hello,", n)
		}(name)
	}

	wg.Wait()
	fmt.Println("All greetings completed")
}
