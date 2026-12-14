package util

func If[T any](judge bool, valueA, valueB T) T {
	if judge {
		return valueA
	}
	return valueB
}

// 运算符 ||
func Or(valueA any, valueB any) any {
	if valueA != nil {
		return valueA
	}
	return valueB
}
