package main

import (
	"fmt"
	"time"
)

// this sintaxe makes the 'done' be readonly
func doWork(done <-chan bool) {
	for {
		select {
		case <-done:
			return
		default:
			fmt.Println("Doing Work")
		}
	}
}

func main() {
	done := make(chan bool)

	go doWork(done)

	time.Sleep(time.Hour * 3)

	// when teh done channel is closed the doWork function will return and ends too
	close(done)

}
