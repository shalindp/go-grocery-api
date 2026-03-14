package helpers

func SumField[T any](items []T, getField func(T) int) int {
	sum := 0
	for _, item := range items {
		sum += getField(item)
	}
	return sum
}
