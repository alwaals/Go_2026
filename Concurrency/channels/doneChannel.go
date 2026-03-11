package channels

import (
	"fmt"
)

func main() {

	send := make(chan int)
	done := make(chan bool)
	go UnBufferedChan(done, send)

	for i := 0; i < 5; i++ {
		send <- i
	}
	close(done)

}

func UnBufferedChan(rec <-chan bool, resp <-chan int) {
	for {
		select {
		case mp := <-resp:
			fmt.Println("Received resp:", mp)
		case <-rec:
			return
		}
	}
}
