package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	wg := &sync.WaitGroup{}
	wg.Add(2)

	counter := 0
	pingch := make(chan struct{})
	pongch := make(chan struct{})

	go func() {
		defer wg.Done()

		for {
			if _, ok := <-pingch; !ok {
				return
			}

			if counter >= 10 {
				close(pongch)
				return
			}

			counter++
			fmt.Println("ping")
			time.Sleep(time.Millisecond * 100)
			pongch <- struct{}{}
		}
	}()

	go func() {
		defer wg.Done()

		for {
			if _, ok := <-pongch; !ok {
				return
			}

			if counter >= 10 {
				close(pingch)
				return
			}

			counter++
			fmt.Println("pong")
			time.Sleep(time.Millisecond * 100)
			pingch <- struct{}{}
		}
	}()

	pingch <- struct{}{}
	wg.Wait()
}
