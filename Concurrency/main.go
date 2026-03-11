package main

import (
	channels "Go_2026/Concurrency/Channels"
	//"time"
)

//"Go26/Concurrency/primitives"

func main() {
	// primitives.Primitives()
	// primitives.ChannelsFunc()

	channels.Buffered()
	channels.UnBuffered()

	// Done channel
	// dd := make(chan bool)
	// go channels.CallDoneChan(dd)
	// time.Sleep(time.Millisecond * 100)
	// close(dd)

	//

}
