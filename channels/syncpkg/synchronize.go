package syncpkg

import (
	"fmt"
	"time"
)

// You can also use channels to synchronize goroutines.
// The simpliest way to do this is to create a channel,
// and then in a goroutine, send a message when the goroutine completes.
// In the waiting function, it should receive the message.
// Since the sender and receiver blocks until both are ready, the waiting
// will block until the sender sends the message.
func doingWork(done chan string) {
	time.Sleep(20 * time.Second)
	done <- "finished"
}

func Synchronize() {
	done := make(chan string)

	// I do some work that takes an indeterminate amount of time.
	// As long as done receives a finish signal, main's receiver will block.
	go doingWork(done)

	// main's receiver. This blocks until it gets a message.
	msg := <-done
	fmt.Println(msg)
}
