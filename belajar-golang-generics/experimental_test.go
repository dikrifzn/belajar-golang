package belajar_golang_generics

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/exp/constraints"
)

func ExperimentalMin[T constraints.Ordered](first, second T) T {
	if first < second {
		return first
	} else {
		return second
	}
}

func TestExperimentalMin(t *testing.T) {
	assert.Equal(t, 1, ExperimentalMin(1, 2))
	assert.Equal(t, 1.5, ExperimentalMin(1.5, 2.5))
}

func TestExperimentalMaps(t *testing.T) {
	first := map[string]string{
		"Name": "Dikri",
	}
	second := map[string]string{
		"Name": "Dikri",
	}
	assert.Equal(t, first, second)
}
