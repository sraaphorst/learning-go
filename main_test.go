package main

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestReverseReverse(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	properties := gopter.NewProperties(parameters)

	properties.Property("reversing twice yields the same string", prop.ForAll(
		func(s string) bool {
			return Reverse(Reverse(s)) == s
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}
