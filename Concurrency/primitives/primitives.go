package primitives

import (
	"fmt"
	"time"
)

func Primitives() {

	go someFunc("1")
	go someFunc("2")
	go someFunc("3")

	time.Sleep(time.Second * 2)
	fmt.Println("Main ended!")

}
func someFunc(val string) {
	fmt.Println("Val:", val)
}

func ChannelsFunc() {
	ch := make(chan string)
	go func() {
		ch <- "Hello, got message from ChannelsFunc!"
	}()
	msg := <-ch
	fmt.Println(msg)
}
