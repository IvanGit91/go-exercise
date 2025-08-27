package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	var emptySlice []byte
	sliceOfInts := []int{0, 1, 2, 3}
	fmt.Println(unsafe.Sizeof(emptySlice))  // 24
	fmt.Println(unsafe.Sizeof(sliceOfInts)) // 24

	// method 1
	sizeOfArray := unsafe.Sizeof(sliceOfInts[0]) * uintptr(len(sliceOfInts))
	fmt.Println(sizeOfArray) // 32

	// method 2
	sizeOfArray2 := uintptr(len(sliceOfInts)) * reflect.TypeOf(sliceOfInts).Elem().Size()
	fmt.Println(sizeOfArray2) // 32
}
