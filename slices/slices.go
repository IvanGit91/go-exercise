package main

import (
	"fmt"
)

/*

A slice is a reference type that includes three main components:

- Pointer to the array. This pointer points to the first element of the slice in the underlying array (the ‘slice’ type in Go is an abstraction built over the array type).

- Length. This is the number of stored elements in the slice. The length determines the current size of the slice, and it can be obtained using the len(slice) function.

- Capacity. The capacity of a slice determines how many elements it can contain without the need to expand the underlying array.
  The capacity can be equal to or larger than the length of the slice, and it can be obtained using the cap(slice) function.

*/

func main() {
	q1()
	q2()
	q3()
}

func q1() {
	// The question was: What will the lines fmt.Println(x) and fmt.Println(y) output?
	var x []int      // x=[], len=0, cap=0
	x = append(x, 1) // x=[1], len=1, cap=1
	x = append(x, 2) // x=[1, 2], len=2, cap=2
	x = append(x, 3) // x=[1, 2, 3], len=3, cap=4
	y := x           // y=[1, 2, 3], len=3, cap=4
	x = append(x, 4) // x=[1, 2, 3, 4], len=4, cap=4
	y = append(y, 5) // x=[1, 2, 3, 5], len=4, cap=4
	x[0] = 0         // x=[0, 2, 3, 5], len=4, cap=4

	fmt.Println(x) // x=[0, 2, 3, 5], len=4, cap=4
	fmt.Println(y) // y=[0, 2, 3, 5], len=4, cap=4
}

func q2() {
	//What will fmt.Println(x) and fmt.Println(y) output here?
	x := []int{1, 2, 3, 4} // x=[1,2,3,4], len=4, cap=4
	y := x                 // y=[1,2,3,4], len=4, cap=4
	/*
		The fact is that at the moment of adding a new element to x and y, the slice had a length of 4 and a capacity of 4.
		During the x = append(x, 5) the slice expanded into a new area of memory, where the capacity now became equal to 8.
		Now x and y stopped referring to the same first element of the slice, and ended up in different areas of memory.
	*/
	x = append(x, 5) // x=[1,2,3,4,5], len=5, cap=8
	y = append(y, 6) // y=[1,2,3,4,6], len=5, cap=8
	x[0] = 0         // x=[0,2,3,4,5], len=5, cap=8

	fmt.Println(x) // x=[0,2,3,4,5], len=5, cap=8
	fmt.Println(y) // y=[1,2,3,4,6], len=5, cap=8
}

func q3() {
	// What will fmt.Println(x) and fmt.Println(y) print?
	x := []int{1, 2, 3, 4, 5} // [1,2,3,4,5], len=5, cap=5
	// Next, when we add a new element to the slice, which has len = cap, slice expansion will occur, the capacity will double to 10:
	x = append(x, 6) // [1,2,3,4,5,6], len=6, cap=10
	x = append(x, 7) // [1,2,3,4,5,6, 7], len=7, cap=10
	/*
		The length of the slice in our case will be equal to the length of the original slice minus the first index of the slice: len(a) = 7 — 4 = 3.

		Meanwhile, the capacity of the slice is calculated as the capacity of the original slice minus the first index of the slice: cap(a) = 10 — 4 = 6.
	*/
	a := x[4:]         // [5,6,7], len=3, cap=6
	y := alterSlice(a) // [10, 6, 7, 11], len=4, cap=6

	fmt.Println(a) // a=[10, 6, 7], len=3, cap=4
	fmt.Println(x) // [1,2,3,4,10,6,7], len=7, cap=10
	fmt.Println(y) // [10, 6, 7, 11]
}

func alterSlice(a []int) []int {
	a[0] = 10
	a = append(a, 11)
	return a
}
