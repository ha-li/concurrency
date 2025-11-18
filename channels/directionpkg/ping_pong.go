package directionpkg

import (
	"fmt"
)

// you can make the channel directional, this insures you are using it correctly.
// in ping, the channel is a receiver.
func ping(pings chan<- string, msg string) {
	pings <- msg
}

// in pong, pings is the sender, pong is the receiver.
func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}

func Ping_pong() {
	pings := make(chan string, 1)
	pongs := make(chan string, 1)
	ping(pings, "passed message")
	pong(pings, pongs)
	// finally pongs is the sender to fmt
	fmt.Println(<-pongs)
}
