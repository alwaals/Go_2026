package channels

import "fmt"

func Buffered() {
	buf := make(chan int, 5)
	buf <- 10
	buf <- 20
	buf <- 30
	buf <- 40
	buf <- 50

	close(buf)
	for res := range buf {
		fmt.Println("Buf:", res)
	}
}
func UnBuffered() {
	unbuff := make(chan int)

	go func() {
		for i := 0; i < 5; i++ {
			unbuff <- i
		}
		close(unbuff)
	}()

	for res := range unbuff {
		fmt.Println("UnBuff:", res)
	}

}

func CallDoneChan(dd <-chan bool) {
	for {
		select {
		case <-dd:
			return
		default:
			fmt.Println("Doing work!")
		}
	}
}
