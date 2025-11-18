package main

import (
	// "concurrency/channels/selectpkg"
	"concurrency/channels/directionpkg"
	// "concurrency/channels/syncpkg"
)

func main() {
	// selectpkg.Multi()
	// syncpkg.Synchronize()
	directionpkg.Ping_pong()
	// fmt.Println("hello world")
}
