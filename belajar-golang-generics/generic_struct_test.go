package belajar_golang_generics

type Data[T any] struct {
	First  T
	Second T
}

// func TestData[T any](first, second T) {
// 	data := Data[string]{
// 		First:  "Dikri",
// 		Second: "Rizki",
// 	}
// 	fmt.Println(data)
// }
