package mappers

func MapSlicePtr[T any, R any](items []T, fn func(*T) *R) []*R {
	result := make([]*R, 0, len(items))

	for i := range items {
		result = append(result, fn(&items[i]))
	}

	return result
}
