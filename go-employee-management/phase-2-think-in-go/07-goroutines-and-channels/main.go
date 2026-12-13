package main

func main() {
	// ------------------ goroutines basics--------------------

	mainGoroutineExample()
	// var wg sync.WaitGroup

	// for i := 1; i <= 5; i++ {
	// 	wg.Add(1)

	// 	go func() {
	// 		defer wg.Done()
	// 		fmt.Println(i)
	// 		}()
	// 	}
	// 	for i := 1; i <= 5; i++ {
	// 		fmt.Println(i*2)
	// 	}

	// 	wg.Wait()

	// ------------------ anonymous go-routines --------------------
	anonymousGoroutineExample()

}
