package helpers

import "sync"

func WhenAll[T any](fns ...func() T) []T {
	var wg sync.WaitGroup
	results := make([]T, len(fns))

	wg.Add(len(fns))

	for i, fn := range fns {
		go func(i int, fn func() T) {
			defer wg.Done()
			results[i] = fn()
		}(i, fn)
	}

	wg.Wait()
	return results
}
