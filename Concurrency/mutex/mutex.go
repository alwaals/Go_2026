package main

import (
	"fmt"
	"sync"
)

var mut sync.Mutex

func main() {
	var wg sync.WaitGroup
	inp := []int{1, 2, 3, 4, 5}
	resp := make([]int, len(inp))
	for i, val := range inp {
		wg.Add(1)
		go criticalSection(&wg, &resp[i], val)
	}
	wg.Wait()
	fmt.Println("Resp:", resp)

}
func criticalSection(wg *sync.WaitGroup, resp *int, inp int) {
	defer wg.Done()
	mut.Lock()
	*resp = inp * 2
	mut.Unlock()
}
