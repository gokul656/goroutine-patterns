package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := &sync.WaitGroup{}
	wg.Add(2)

	oddch := make(chan struct{})
	evench := make(chan struct{})

	go func() {
		defer wg.Done()

		for i := 97; i <= 122; i += 2 {
			if _, ok := <-oddch; !ok {
				return
			}

			fmt.Println(string(i))

			if i+1 <= 122 {
				evench <- struct{}{}
			} else {
				close(evench)
			}
		}
	}()

	go func() {
		defer wg.Done()

		for i := 98; i <= 122; i += 2 {
			if _, ok := <-evench; !ok {
				return
			}

			fmt.Println(string(i))
			if i+1 <= 122 {
				oddch <- struct{}{}
			} else {
				close(oddch)
			}
		}

	}()

	oddch <- struct{}{}

	wg.Wait()
}
