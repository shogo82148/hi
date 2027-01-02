package hi

import (
	"cmp"
	"math/rand/v2"
	"slices"

	"github.com/shogo82148/hi/optional"
	"github.com/shogo82148/hi/sets"
	"github.com/shogo82148/hi/tuple"
)

//go:generate ./generate-zip.pl
//go:generate ./generate-unzip.pl

// Addable is a type that can be added and subtracted.
type Addable interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~complex64 | ~complex128
}

// Map calls mapper on each element of a and returns the result of its result in a slice.
func Map[S1 ~[]T1, S2 []T2, T1, T2 any](a S1, mapper func(int, T1) T2) S2 {
	ret := make(S2, len(a))
	for i, v := range a {
		ret[i] = mapper(i, v)
	}
	return ret
}

// Filter iterates over elements of collection, returning a slice of all elements predicate returns true for.
func Filter[S ~[]T, T any](a S, filter func(int, T) bool) S {
	ret := make(S, 0, len(a))
	for i, v := range a {
		if filter(i, v) {
			ret = append(ret, v)
		}
	}
	return ret
}

// FilterFalse iterates over elements of collection, returning a slice of all elements predicate returns false for.
func FilterFalse[S ~[]T, T any](a S, filter func(int, T) bool) S {
	ret := make(S, 0, len(a))
	for i, v := range a {
		if !filter(i, v) {
			ret = append(ret, v)
		}
	}
	return ret
}

// Without returns a new slice with all occurrences of values removed from a.
// It preserves the order and duplicates of the remaining elements.
func Without[S ~[]T, T comparable](a S, values ...T) S {
	excluded := sets.New(values...)
	return FilterFalse(a, func(_ int, v T) bool {
		return excluded.Contains(v)
	})
}

// GroupBy returns a map of slices, where each slice contains elements of a grouped by the result of f.
func GroupBy[S ~[]T, T any, K comparable](a S, f func(int, T) K) map[K]S {
	ret := make(map[K]S)
	for i, v := range a {
		k := f(i, v)
		ret[k] = append(ret[k], v)
	}
	return ret
}

// Chunk creates a slice of elements split into groups the length of size.
func Chunk[S ~[]T, T any](a S, size int) []S {
	if size <= 0 {
		panic("size must be positive")
	}
	ret := make([]S, 0, (len(a)+size-1)/size)
	for i := 0; i < len(a); i += size {
		end := min(i+size, len(a))
		ret = append(ret, a[i:end])
	}
	return ret
}

// Slice returns a Python-like slice of s.
// Unlike Go's builtin slice, Slice can handle negative indices and step,
// and always returns a new slice.
// Negative indices count from the end of the slice (-1 means the last element).
func Slice[S ~[]T, T any](s S, start, stop, step int) S {
	if start < 0 {
		start += len(s)
	}
	if start < 0 {
		start = 0
	} else if start > len(s) {
		start = len(s)
	}

	if stop < 0 {
		stop += len(s)
	}
	if stop < 0 {
		stop = 0
	} else if stop > len(s) {
		stop = len(s)
	}

	if step == 0 {
		panic("step must not be zero")
	}

	if step < 0 {
		ret := make(S, 0, (start-stop-step-1)/(-step))
		for i := start; i > stop; i += step {
			ret = append(ret, s[i])
		}
		return ret
	} else {
		ret := make(S, 0, (stop-start+step-1)/step)
		for i := start; i < stop; i += step {
			ret = append(ret, s[i])
		}
		return ret
	}
}

// Chain returns a slice of all elements from all slices.
// To flatten a slice of slices, use [Flatten].
func Chain[S ~[]T, T any](a ...S) []T {
	return slices.Concat(a...)
}

// Compress makes a slice of the elements in a for which the corresponding element in selectors is true.
func Compress[S ~[]T, T any](a S, selectors []bool) S {
	l := min(len(a), len(selectors))
	ret := make(S, 0, l)
	for i := range l {
		if selectors[i] {
			ret = append(ret, a[i])
		}
	}
	return ret
}

// Drop returns a new slice with the first n elements of a removed.
// If n is greater than or equal to the length of a, it returns an empty slice.
// It returns nil if a is nil.
// It panics if n is negative.
func Drop[S ~[]T, T any](a S, n int) S {
	if n < 0 {
		panic("n must be non-negative")
	}
	return slices.Clone(a[min(n, len(a)):])
}

// DropRight returns a new slice with the last n elements of a removed.
// If n is greater than or equal to the length of a, it returns an empty slice.
// It returns nil if a is nil.
// It panics if n is negative.
func DropRight[S ~[]T, T any](a S, n int) S {
	if n < 0 {
		panic("n must be non-negative")
	}
	return slices.Clone(a[:max(len(a)-n, 0)])
}

// DropRightWhile returns a slice of the remaining elements after dropping the longest suffix of elements that satisfy predicate.
// The predicate is called from the last element toward the first, and is not called again once it returns false.
// If all elements satisfy predicate, it returns an empty slice.
// It returns nil if a is nil.
func DropRightWhile[S ~[]T, T any](a S, predicate func(int, T) bool) S {
	for i, v := range slices.Backward(a) {
		if !predicate(i, v) {
			return slices.Clone(a[:i+1])
		}
	}
	return slices.Clone(a[:0])
}

// DropWhile returns a slice of the remaining elements after dropping the longest prefix of elements that satisfy predicate.
// If all elements satisfy predicate, it returns an empty slice.
// It returns nil if a is nil.
func DropWhile[S ~[]T, T any](a S, predicate func(int, T) bool) S {
	for i, v := range a {
		if !predicate(i, v) {
			return slices.Clone(a[i:])
		}
	}
	return slices.Clone(a[len(a):])
}

// Fill sets the elements of a from start up to, but not including, end to value.
// Unlike most functions in this package, it modifies a in place.
// Negative indices count from the end of the slice (-1 means the last element),
// and out-of-range indices are clamped to the bounds of a.
// If the resulting range is empty, a is not modified.
//
// Use Fill(a, value, 0, len(a)) to fill the whole slice.
func Fill[S ~[]T, T any](a S, value T, start, end int) {
	start, end = clampIndex(start, len(a)), clampIndex(end, len(a))
	for i := start; i < end; i++ {
		a[i] = value
	}
}

// clampIndex converts an index that may be negative or out of range into the range [0, n].
// Negative indices count from the end (-1 means the last element).
func clampIndex(i, n int) int {
	if i < 0 {
		i += n
	}
	return min(max(i, 0), n)
}

// FindIndex returns the index of the first element of a that satisfies predicate.
// It returns -1 if no element satisfies predicate.
// predicate is not called again once it returns true.
func FindIndex[T any](a []T, predicate func(index int, value T) bool) int {
	for i, v := range a {
		if predicate(i, v) {
			return i
		}
	}
	return -1
}

// FindLastIndex returns the index of the last element of a that satisfies predicate.
// It returns -1 if no element satisfies predicate.
// It searches from the end of a, and predicate is not called again once it returns true.
func FindLastIndex[T any](a []T, predicate func(index int, value T) bool) int {
	for i := len(a) - 1; i >= 0; i-- {
		if predicate(i, a[i]) {
			return i
		}
	}
	return -1
}

// FlatMap calls mapper on each element of a and returns a slice of all elements from the results.
// The results are flattened by one level.
func FlatMap[S1 ~[]T1, S2 ~[]T2, T1, T2 any](a S1, mapper func(int, T1) S2) []T2 {
	var ret []T2
	for i, v := range a {
		ret = append(ret, mapper(i, v)...)
	}
	return ret
}

// Flatten returns a slice of all elements from the slices in a.
// It flattens a by one level.
func Flatten[S ~[]T, T any](a []S) []T {
	return slices.Concat(a...)
}

// FromPairs returns a map made from the key-value pairs in a.
// The first value of each pair is the key, and the second is the value.
// If a has duplicate keys, the last one wins.
// It always returns a non-nil map.
func FromPairs[S ~[]tuple.Tuple2[K, V], K comparable, V any](a S) map[K]V {
	ret := make(map[K]V, len(a))
	for _, kv := range a {
		ret[kv.V1] = kv.V2
	}
	return ret
}

// Head returns the first element of a.
// It returns [optional.None] if a is empty.
func Head[S ~[]T, T any](a S) optional.Optional[T] {
	if len(a) == 0 {
		return optional.None[T]()
	}
	return optional.New(a[0])
}

// IndexOf returns the index of the first element of a that is equal to value.
// It returns -1 if a does not contain value.
// To search with a predicate, use [FindIndex].
func IndexOf[T comparable](a []T, value T) int {
	return slices.Index(a, value)
}

// Initial returns a new slice with all but the last element of a.
// If a is empty, it returns an empty slice.
// It returns nil if a is nil.
// To remove more than one element, use [DropRight].
func Initial[S ~[]T, T any](a S) S {
	return DropRight(a, 1)
}

// Intersection returns a new slice of unique values that are included in all of the given slices.
// The order of the values is determined by their first occurrences in the first slice.
// If no slices are given, it returns an empty slice.
// Values that are not equal to themselves, such as NaN, are never included.
func Intersection[S ~[]T, T comparable](slices ...S) S {
	if len(slices) == 0 {
		return S{}
	}
	first, rest := slices[0], slices[1:]

	// counts[v] is the number of slices in rest that contain v, as long as no slice has missed it.
	counts := make(map[T]int, len(first))
	for _, v := range first {
		counts[v] = 0
	}
	for i, s := range rest {
		for _, v := range s {
			if n, ok := counts[v]; ok && n == i {
				counts[v] = i + 1
			}
		}
	}

	ret := S{}
	for _, v := range first {
		if n, ok := counts[v]; ok && n == len(rest) {
			ret = append(ret, v)
			delete(counts, v) // include each value only once.
		}
	}
	return ret
}

// Pairwise makes a slice of all adjacent pairs of elements.
func Pairwise[S ~[]T, T any](a S) []tuple.Tuple2[T, T] {
	if len(a) < 2 {
		return nil
	}
	ret := make([]tuple.Tuple2[T, T], len(a)-1)
	for i := 1; i < len(a); i++ {
		ret[i-1] = tuple.New2(a[i-1], a[i])
	}
	return ret
}

// TakeWhile returns a slice of the longest prefix of elements that satisfy predicate f.
func TakeWhile[S ~[]T, T any](a S, f func(int, T) bool) S {
	for i, v := range a {
		if !f(i, v) {
			return slices.Clone(a[:i])
		}
	}
	return slices.Clone(a)
}

// RepeatN returns a slice consisting of n copies of v.
func RepeatN[T any](v T, n int) []T {
	if n < 0 {
		panic("n must be positive")
	}
	ret := make([]T, n)
	for i := range ret {
		ret[i] = v
	}
	return ret
}

// Count counts the number of elements in the collection that compare equal to value.
func Count[T comparable](a []T, value T) int {
	var count int
	for _, v := range a {
		if v == value {
			count++
		}
	}
	return count
}

// CountBy counts the number of elements that counter returns true.
func CountBy[T any](a []T, counter func(int, T) bool) int {
	var count int
	for i, v := range a {
		if counter(i, v) {
			count++
		}
	}
	return count
}

// Any returns whether a has value at least one.
func Any[T comparable](a []T, value T) bool {
	return slices.Contains(a, value)
}

// AnyBy returns whether a has an element for that f returns true.
func AnyBy[T any](a []T, f func(index int, value T) bool) bool {
	for i, v := range a {
		if f(i, v) {
			return true
		}
	}
	return false
}

// All returns whether all elements of a are value.
func All[T comparable](a []T, value T) bool {
	for _, v := range a {
		if v != value {
			return false
		}
	}
	return true
}

// AllBy returns whether f returns true for all elements in a.
func AllBy[T any](a []T, f func(int, T) bool) bool {
	for i, v := range a {
		if !f(i, v) {
			return false
		}
	}
	return true
}

// Max returns the maximal value in a.
func Max[S ~[]T, T cmp.Ordered](a S) optional.Optional[T] {
	if len(a) == 0 {
		return optional.None[T]()
	}
	return optional.New(slices.Max(a))
}

// Min returns the minimal value in a.
func Min[S ~[]T, T cmp.Ordered](a S) optional.Optional[T] {
	if len(a) == 0 {
		return optional.None[T]()
	}
	return optional.New(slices.Min(a))
}

// Shuffle returns a shuffled copy of a.
func Shuffle[S ~[]T, T any](a S) S {
	ret := slices.Clone(a)
	rand.Shuffle(len(ret), func(i, j int) {
		ret[i], ret[j] = ret[j], ret[i]
	})
	return ret
}

// Sample returns a random element from a.
func Sample[S ~[]T, T any](a S) optional.Optional[T] {
	if len(a) == 0 {
		return optional.None[T]()
	}
	return optional.New(a[rand.IntN(len(a))])
}

// SampleN returns n random elements from a.
func SampleN[S ~[]T, T any](a S, n int) S {
	if n < 0 {
		panic("n must be positive")
	}
	ret := make([]T, 0, n)
	for i := range len(a) {
		j := rand.IntN(i + 1)
		if i < n {
			ret = append(ret, a[i])
			ret[i], ret[j] = ret[j], ret[i]
		} else if j < n {
			ret[j] = a[i]
		}
	}
	return ret
}
