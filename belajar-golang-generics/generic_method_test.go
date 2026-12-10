package belajar_golang_generics

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func (d *Data[T]) SayHello(name string) string {
	return "hello " + name
}

func (d *Data[T]) ChangeFirst(first T) T {
	d.First = first
	return d.First
}

func TestGenericMethod(t *testing.T) {
	data := Data[string]{
		First:  "Dikri",
		Second: "Rizki",
	}
	assert.Equal(t, "hello Dikri", data.SayHello("Dikri"))
	assert.Equal(t, "Rizki", data.ChangeFirst("Rizki"))
}
