package belajar_golang_generics

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type Number interface {
	~int | int8 | int16 | int32 | int64 | float32 | float64
}

func Min[T Number](first, second T) T {
	if first < second {
		return first
	} else {
		return second
	}
}

func TestMIn(t *testing.T) {
	assert.Equal(t, 1, Min[int](1, 2))
	assert.Equal(t, 1.5, Min[float64](1.5, 2.5))
	assert.Equal(t, int8(1), Min[int8](1, 2))
	assert.Equal(t, int16(1), Min[int16](1, 2))
	assert.Equal(t, int32(1), Min[int32](1, 2))
	assert.Equal(t, int64(1), Min[int64](1, 2))
	assert.Equal(t, float32(1.5), Min[float32](1.5, 2.5))
}

func TestTypeInference(t *testing.T) {
	assert.Equal(t, 1, Min(1, 2))
	assert.Equal(t, 1.5, Min(1.5, 2.5))
	assert.Equal(t, int8(1), Min(int8(1), int8(2)))
	assert.Equal(t, int16(1), Min(int16(1), int16(2)))
	assert.Equal(t, int32(1), Min(int32(1), int32(2)))
	assert.Equal(t, int64(1), Min(int64(1), int64(2)))
	assert.Equal(t, float32(1.5), Min(float32(1.5), float32(2.5)))
}