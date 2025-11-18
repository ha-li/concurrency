package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"
)

func count(n int) {
	for i := range n {
		fmt.Println(i)
	}
}

func fetch(url string) {
	fmt.Println("fetching ", url)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("error fetching ", url, err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("error reading body ", url, err)
		return
	}
	fmt.Println(string(body))

	fmt.Println("done fetching ", url)
}

// Without any concurrency, the code will first print to 1000, then print 500.
// With concurrency, the goroutine and the for loop in main will run concurrently.
// Once the main function ends, the program will exit without waiting for the goroutine to complete.
// By adding a time.Sleep for 1 sec, the can ensure that the goroutine has enough time to complete.
// But this is not good practice, as it is not guaranteed that the goroutine will complete in time.
func main() {

	urls := []string{
		"https://www.google.com",
		"https://www.golang.org",
		"https://www.github.com",
	}
	wg := sync.WaitGroup{}

	for _, url := range urls {
		wg.Go(func() { // wg.Go handles wg.Add, wg.Done automatically
			// count(1000)
			fetch(url)
		})
	}
	wg.Wait()

	/* wrapper(func() {
		count(1000)
	}) */
}

func wrapper(f func()) {
	fmt.Println("Wrapper starting")
	defer fmt.Println("Wrapper done")
	f()
}
