package main

import (
	"fmt"
	"sync"
)

func main() {
	//incomplete()
	complete()
}

func incomplete() {
	ch := make(chan *int, 4)
	array := []int{1, 2, 3, 4}
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		for _, value := range array {
			ch <- &value
		}
	}()
	go func() {
		for value := range ch {
			fmt.Println(*value) // what will be printed here?
		}
		wg.Done()
	}()

	wg.Wait()
}

func complete() {
	ch := make(chan *int, 4)
	array := []int{1, 2, 3, 4}
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		for _, value := range array {
			v := value
			ch <- &v
		}
		close(ch)
	}()
	go func() {
		for value := range ch {
			fmt.Println(*value) // what will be printed here?
		}
		wg.Done()
	}()

	wg.Wait()
}
