package helpers

func SumField[T any](items []T, getField func(T) int) int {
	sum := 0
	for _, item := range items {
		sum += getField(item)
	}
	return sum
}

func Find[T any](slice []T, predicate func(T) bool) *T {
	for i := range slice {
		if predicate(slice[i]) {
			return &slice[i]
		}
	}
	return nil
}
