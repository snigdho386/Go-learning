package main

import "fmt"

// In this lesson we will cover
// 1. Different ways of array declaration
// 2. The len function
// 3. Accessing array elements by their index
// 4. Trying to access array elements outside range
// 5. Two dimensional array

func main() {

	// Array declaration basic form
	// var a [5]int
	// fmt.Println(a)

	//Array declaration with elemenets
	// a := [5]int{1, 2, 3, 4, 5}
	// fmt.Println(a)

	// Sparse array declaration
	// a := [5]int{5, 2: 10, 50}
	// fmt.Println(a)

	// Implicit length decalaration
	// a := [...]int{3, 4, 1, 2}
	// fmt.Println(a)

	// len function to calculate the length of the array
	// fmt.Println(len(a))

	// Accessing array elements
	// b := a[3]
	// fmt.Println(b)

	a := [2][2]int{{1, 2}, {3, 4}}
	fmt.Println(a)

}
