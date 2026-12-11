package main

import (
	"fmt"
)

func main() {

	// Nil slice
	// var a []int
	// fmt.Println(a == nil)

	// Empty slice
	// a = []int{}
	// fmt.Println(a == nil)

	// Different ways of declaring and intializing values
	// a := []int{1, 2, 3, 4, 5}
	// fmt.Println(a)

	// a := []int{5, 2: 10, 50}
	// fmt.Println(a)

	//Make function
	// a := make([]int, 5)
	// fmt.Println(len(a))
	// fmt.Println(cap(a))
	// a := make([]string, 5, 10)
	// fmt.Println(len(a))
	// fmt.Println(cap(a))

	// a := make([]int, 0)
	// fmt.Printf("Len = %d ,cap = %d \n", len(a), cap(a))

	// a = append(a, 10)
	// fmt.Printf("Len = %d ,cap = %d \n", len(a), cap(a))

	// a = append(a, 10, 15, 20)
	// fmt.Printf("Len = %d ,cap = %d \n", len(a), cap(a))

	// a = append(a, 10, 15, 20)
	// fmt.Printf("Len = %d ,cap = %d ", len(a), cap(a))

	// a := []int{1, 2, 3, 4}
	// b := []int{10, 20, 30, 40}

	// a = append(a, b...)

	// fmt.Println(a)

	// Rippling effect of creating slice from another slice

	// a := []int{10, 30, 5, 4, 2}

	// fmt.Println(a)

	// slice1 := a[:2]
	// slice2 := a[:3]

	// slice2[2] = 99

	// fmt.Println(slice1, a)

	// mp := map[string]int{
	// 	"Foobar": 2,
	// }

	var mp map[string]int

	fmt.Println(mp == nil)

	mp = map[string]int{}

	fmt.Println(mp == nil)

}
