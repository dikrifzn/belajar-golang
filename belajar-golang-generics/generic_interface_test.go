package belajar_golang_generics

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type GetterSetter[T any] interface {
	GetValue() T
	SetValue(value T)
}

func ChangeValue[T any](gs GetterSetter[T], newValue T) T {
	gs.SetValue(newValue)
	return gs.GetValue()
}

type MyData[T any] struct {
	Value T
}

func (d *MyData[T]) GetValue() T {
	return d.Value
}

func (d *MyData[T]) SetValue(value T) {
	d.Value = value
}

func TestGenericInterface(t *testing.T) {
	myData := MyData[string]{}

	result := ChangeValue[string](&myData, "Dikri")

	assert.Equal(t, "Dikri", result)
	assert.Equal(t, "Dikri", myData.Value)
}
