package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := &sync.WaitGroup{}
	wg.Add(5)

	channels := make([]chan int, 5)
	for i := range 5 {
		channels[i] = make(chan int)
	}

	for i := range 5 {
		curr := channels[i]
		next := channels[(i+1)%5]

		go func(i int, curr, next chan int) {
			defer wg.Done()
			for count := range curr {
				if count > 50 {
					for j := range 5 {
						if channels[j] != curr {
							close(channels[j])
						}
					}
					return
				}

				fmt.Printf("routine %d: %d\n", i+1, count)
				next <- count + 1
			}
		}(i, curr, next)
	}

	channels[0] <- 1
	wg.Wait()
}

func trail() {

	wg := &sync.WaitGroup{}
	wg.Add(5)

	channels := make([]chan int, 5)
	for i := range 5 {
		channels[i] = make(chan int)
		go func(i int, ch chan int) {
			defer wg.Done()
			for count := range ch {
				fmt.Printf("rountine %d: %d\n", i+1, count)
			}
		}(i, channels[i])
	}

	for i := range 50 {
		channels[i%5] <- i + 1
	}

	for i := range 5 {
		close(channels[i])
	}
	wg.Wait()

}
