package main

import (
	"fmt"
	"slices"
)

func chapter03() {
	fmt.Println("*** CHAPTER 3 ***")

	// ARRAYS
	fmt.Println("* ARRAYS *")
	// Rarely used in Go, as they are too rigid.
	// Size of array is considered to be part of type of array, so
	// arrays cannot have their size determined by variables: const is okay.
	// Thus, you cannot write functions that work on arrays of generic size!

	// All initialized to 0.
	var x1 [3]int
	fmt.Println(x1)

	// Use an array literal to initialize to actual values.
	var x2 [3]int = [3]int{1, 2, 3}
	fmt.Println(x2)

	// Sparse array: only indicate elements not set to 0.
	var x3 = [12]int{1, 5: 4, 6, 10: 100, 15}
	fmt.Println(x3)

	// When using literal, can leave out size:
	var x4 = [...]int{0, 5: 3, 9: 11, 12, 22: 4}
	fmt.Printf("x4 = %v, len=%d\n", x4, len(x4))

	// No true multidimensional arrays.
	var x5 [2][3]int = [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Printf("x5 = %v, len=%d\n", x5, len(x5))
	fmt.Println()

	// SLICES
	fmt.Println("* SLICES *")

	// Use [] for slices.
	var x6 = [][]int{{1, 2, 3, 4}, {5, 6}, {7, 8, 9}}
	fmt.Printf("x6 = %v, len=%d\n", x6, len(x6))
	for i := range x6 {
		fmt.Printf("x5[%d] = %v, len=%d\n", i, x6[i], len(x6[i]))
	}

	// A nil slice.
	var x7 []int
	fmt.Printf("x7 = %v, len=%d\n", x7, len(x7))

	// You cannot compare slices with == or != except to check if nil.
	var x8 = []int{1, 2, 3}
	var x9 = []int{1, 2, 3}
	fmt.Printf("x8 = %v, len=%d\n", x8, len(x8))
	fmt.Printf("x9 = %v, len=%d\n", x9, len(x9))
	fmt.Println(x8 == nil)
	fmt.Println(cmp(x8, x9))
	fmt.Println(slices.Equal(x8, x9))

	// * APPEND *
	// Slices can grow with append. You can append elements or a slice.
	// NOTE: This shows how Go is call-by-value: you cannot mutate parameters, which are copied.
	var x10 []int

	// Append elements.
	x11 := append(x10, 1, 2, 3, 4)

	// Append slice.
	x11 = append(x11, x6[1]...)

	fmt.Printf("x10 = %v, len=%d\n", x10, len(x10))
	fmt.Printf("x11 = %v, len=%d\n", x11, len(x11))

}

// Function to compare two slices. Same as slices.Equals.
func cmp(a []int, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
