package belajar_golang_generics

import (
	"fmt"
	"testing"
)

func LengthString[T string](param T) T {
	fmt.Println(param)
	return param
}

func LengthInt[T int](param T) T {
	fmt.Println(param)
	return param
}

func Length[T interface{}](param T) T {
	fmt.Println(param)
	return param
}

func TestLength(t *testing.T) {
	var result string = Length[string]("Hello, World!")
	fmt.Println(result)

	var resultInt int = Length[int](42)
	fmt.Println(resultInt)
}
