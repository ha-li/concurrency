package selectpkg

import (
	"fmt"
	"time"
)

func Multi() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "hello"
	}()

	go func() {
		time.Sleep(1 * time.Second)
		ch2 <- "world"
	}()

	// since we are working with 2 channels and we want to get
	// the message from both, we need to iterate 2 times.
	// send/receive blocks until both sender and receiver are ready.
	// so each iteration, one of the channels will be ready and will get selected.
	// the select in the for loop allows switch between the channels, whichever if ready first.
	// Only 1 channel will be selected in each for loop.
	for i := 0; i < 2; i++ {
		time.Sleep(3 * time.Second)
		select {
		case msg := <-ch1:
			fmt.Println("message ch1", msg)
		case msg := <-ch2:
			fmt.Println("message ch2 ", msg)
		}
	}

	// fmt.Println("hello world")
}
