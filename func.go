package hi

import "sync"

// Zero returns a zero value of the type.
func Zero[T any]() T {
	var zero T
	return zero
}

// Negate returns a function that negates the result of f.
func Negate[F ~func(T) bool, T any](f F) F {
	return func(v T) bool {
		return !f(v)
	}
}

// Negate2 returns a function that negates the result of f.
func Negate2[F ~func(T, U) bool, T, U any](f F) F {
	return func(v T, w U) bool {
		return !f(v, w)
	}
}

// Before returns a function that invokes f while it is called less than n times.
// Subsequent calls do nothing.
// The returned function is safe for concurrent use by multiple goroutines.
func Before(n int, f func()) func() {
	var mu sync.Mutex
	remaining := n - 1
	if remaining <= 0 {
		f = nil
	}
	return func() {
		mu.Lock()
		defer mu.Unlock()
		if remaining > 0 {
			remaining--
			fn := f
			if remaining == 0 {
				f = nil
			}
			fn()
		}
	}
}

// BeforeValue returns a function that invokes f while it is called less than n times.
// Subsequent calls return the result of the last invocation of f.
// If n <= 1, f is never invoked and the zero value of T is returned.
// The returned function is safe for concurrent use by multiple goroutines.
func BeforeValue[T any](n int, f func() T) func() T {
	var (
		mu     sync.Mutex
		result T
	)
	remaining := n - 1
	if remaining <= 0 {
		f = nil
	}
	return func() T {
		mu.Lock()
		defer mu.Unlock()
		if remaining > 0 {
			remaining--
			fn := f
			if remaining == 0 {
				f = nil
			}
			result = fn()
		}
		return result
	}
}

// BeforeValues returns a function that invokes f while it is called less than n times.
// Subsequent calls return the results of the last invocation of f.
// If n <= 1, f is never invoked and the zero values of T1 and T2 are returned.
// The returned function is safe for concurrent use by multiple goroutines.
func BeforeValues[T1, T2 any](n int, f func() (T1, T2)) func() (T1, T2) {
	var (
		mu      sync.Mutex
		result1 T1
		result2 T2
	)
	remaining := n - 1
	if remaining <= 0 {
		f = nil
	}
	return func() (T1, T2) {
		mu.Lock()
		defer mu.Unlock()
		if remaining > 0 {
			remaining--
			fn := f
			if remaining == 0 {
				f = nil
			}
			result1, result2 = fn()
		}
		return result1, result2
	}
}
