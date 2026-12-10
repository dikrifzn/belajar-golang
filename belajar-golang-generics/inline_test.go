package belajar_golang_generics

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func FindMin[T interface{ int | float64 }](first, second T) T {

	if first < second {
		return first
	} else {
		return second
	}

}

func TestFindMin(t *testing.T) {
	assert.Equal(t, 1, FindMin(1, 2))
	assert.Equal(t, 1.5, FindMin(1.5, 2.5))
}

func GetFirst[T []E, E any](slice T) E {
	first := slice[0]
	return first
}

func TestGetFirst(t *testing.T) {
	names := []string{"Dikri", "Rizki"}

	first := GetFirst(names)
	assert.Equal(t, "Dikri", first)
}
