package main

import (
	"fmt"
	"math"
	"unicode/utf8"
)

func chapter02() {
	fmt.Println("*** CHAPTER 2 ***")

	// Unicode runes. Note rune is an int32 so it must be converted to string.
	const pronoun rune = '我'
	chinese := "是非常好的男生。"
	chinese = string(pronoun) + chinese
	fmt.Printf("%s: %d -> %d\n", chinese, len(chinese), utf8.RuneCountInString(chinese))

	// Can use `` delimited strings for raw string literals, which are untyped.
	fmt.Println(`Greetings and
"Salutations"`)

	// const in Go is a way to define literals. There is no way to make things immutable.
	const value byte = 100
	fmt.Println(value)

	const cplx complex128 = complex(math.Pi, math.Pi)
	const cpx2 = cplx + 4.2
	fmt.Println(cplx * cplx)

	// Declaring multiple variables of the same type or different types
	var x1, x2 int = 1, 2
	var x3, x4 = math.Pi, "This is pi"
	fmt.Println(x1, x2, x3, x4)

	// Explicit type conversions for variables: literals, however, are untyped.
	var x int = 10
	var y float64 = 30.2
	// Have to convert x to float64
	var sum1 float64 = float64(x) + y
	var sum2 int = x + int(y)
	fmt.Println(sum1, sum2)

	// Many ways to declare variables.
	var i1 = 10                   // Automatically deduces int
	var i2 int                    // Automatically deduces int of value 0
	var i3, i4 = i1 + i2, "Hello" // Declare variables of different types

	// Same thing:
	i5, i6 := i1+i2, "Hello"
	i6 = "no"
	fmt.Println(i3 == i5, i4 == i6)

	// Declaration list
	var (
		i7      int
		i8      = 5
		i9, i10 = i7 + i8, "Hello"
	)
	fmt.Println(i9, i10)

	// := is not valid outside functions, and most common inside functions.
	// Use var when declaring to 0 to make intention clear.
	// var cannot be used to reassign / shadow variables.
	// var x int = 5 <--- illegal, as x already declared in this block.
	fmt.Println(x)

	// Chapter 2 exercises:
	fmt.Println("\nChapter 2 exercises:")
	ex21()
	ex22()
	ex23()
}

func ex21() {
	fmt.Println("Exercise 2.1:")
	var i int = 20
	var f float64 = float64(i)
	fmt.Printf("%d %f\n\n", i, f)
}

func ex22() {
	fmt.Println("Exercise 2.2:")
	const value = 10
	var i int = value
	var f float64 = value
	fmt.Printf("%d %f\n\n", i, f)
}

func ex23() {
	fmt.Println("Exercise 2.3:")
	var b byte = math.MaxUint8
	var smallI int32 = math.MaxInt32
	var bigI uint64 = math.MaxUint64
	b += 1
	smallI += 1
	bigI += 1
	fmt.Printf("maxbyte + 1 = %d\n", b)
	fmt.Printf("maxint32 + 1 = %d\n", smallI)
	fmt.Printf("maxuint64 + 1 = %d\n", bigI)
	fmt.Println()
}
