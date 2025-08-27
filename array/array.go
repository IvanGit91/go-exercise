package main

import (
	"fmt"
)

func main() {
	incomplete3()
	complete3()
}

func incomplete3() {
	array := []int{1, 2, 3, 4}
	newArray := make([]*int, 4)
	for i, value := range array {
		// it has always the same memory address
		fmt.Println(&value)
		newArray[i] = &value
	}
	for _, value := range newArray {
		fmt.Println(*value)
	}
}

func complete3() {
	array := []int{1, 2, 3, 4}
	newArray := make([]*int, 4)
	for i, value := range array {
		// creating a new variable will change his address
		v := value
		fmt.Println(&v)
		newArray[i] = &v
	}
	for _, value := range newArray {
		fmt.Println(*value)
	}
}
