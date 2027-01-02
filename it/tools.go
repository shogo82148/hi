package it

import (
	"cmp"
	"iter"
	"maps"
	"math/rand/v2"

	"github.com/shogo82148/hi"
	"github.com/shogo82148/hi/optional"
	"github.com/shogo82148/hi/sets"
	"github.com/shogo82148/hi/tuple"
)

//go:generate ./generate-zip.pl
//go:generate ./generate-unzip.pl

// SliceIter returns an iterator for the slice.
func SliceIter[S ~[]E, E any](x S) func(func(int, E) bool) {
	return func(yield func(int, E) bool) {
		for i, v := range x {
			if !yield(i, v) {
				break
			}
		}
	}
}

// SliceValues returns an iterator for the slice.
func SliceValues[S ~[]E, E any](x S) func(func(E) bool) {
	return func(yield func(E) bool) {
		for _, v := range x {
			if !yield(v) {
				break
			}
		}
	}
}

// MapIter returns an iterator for the map.
func MapIter[M ~map[K]V, K comparable, V any](x M) func(func(K, V) bool) {
	return func(yield func(K, V) bool) {
		for k, v := range x {
			if !yield(k, v) {
				break
			}
		}
	}
}

// MapKeys returns an iterator for the map.
func MapKeys[M ~map[K]V, K comparable, V any](x M) func(func(K) bool) {
	return func(yield func(K) bool) {
		for k := range x {
			if !yield(k) {
				break
			}
		}
	}
}

// MapValues returns an iterator for the map.
func MapValues[M ~map[K]V, K comparable, V any](x M) func(func(V) bool) {
	return func(yield func(V) bool) {
		for _, v := range x {
			if !yield(v) {
				break
			}
		}
	}
}

// ChanValues returns an iterator for the channel.
func ChanValues[T any](x <-chan T) func(func(T) bool) {
	return func(yield func(T) bool) {
		for v := range x {
			if !yield(v) {
				break
			}
		}
	}
}

// Range returns an iterator for the range.
func Range(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				break
			}
		}
	}
}

// Enumerate returns an iterator that returns (index, value) tuples from seq.
func Enumerate[T any](seq iter.Seq[T]) func(func(int, T) bool) {
	return func(yield func(int, T) bool) {
		var i int
		for v := range seq {
			if !yield(i, v) {
				break
			}
			i++
		}
	}
}

// Append appends all elements of seq to s and returns the resulting slice.
func Append[S ~[]E, E any](s S, seq iter.Seq[E]) S {
	for v := range seq {
		s = append(s, v)
	}
	return s
}

// KeyValues makes an iterator that returns (key, value) tuples from an iterator.
func KeyValues[K, V any](seq iter.Seq[tuple.Tuple2[K, V]]) func(func(K, V) bool) {
	return func(yield func(K, V) bool) {
		for kv := range seq {
			if !yield(kv.V1, kv.V2) {
				break
			}
		}
	}
}

// Keys makes an iterator that returns keys from an iterator.
func Keys[K, V any](seq iter.Seq2[K, V]) func(func(K) bool) {
	return func(yield func(K) bool) {
		for k, _ := range seq {
			if !yield(k) {
				break
			}
		}
	}
}

// Values makes an iterator that returns values from an iterator.
func Values[K, V any](seq iter.Seq2[K, V]) func(func(V) bool) {
	return func(yield func(V) bool) {
		for _, v := range seq {
			if !yield(v) {
				break
			}
		}
	}
}

// Map calls mapper for each element of seq and returns the result in a iterator.
func Map[T1, T2 any](seq iter.Seq[T1], mapper func(T1) T2) func(func(T2) bool) {
	return func(yield func(T2) bool) {
		for v := range seq {
			if !yield(mapper(v)) {
				break
			}
		}
	}
}

// Map2 calls mapper for each element of seq and returns the result in a iterator.
func Map2[K1, V1, K2, V2 any](seq iter.Seq2[K1, V1], mapper func(K1, V1) (K2, V2)) func(func(K2, V2) bool) {
	return func(yield func(K2, V2) bool) {
		for k, v := range seq {
			if !yield(mapper(k, v)) {
				break
			}
		}
	}
}

// Filter returns an iterator that filters elements from data returning only those
// that have a corresponding element in selectors that evaluates to True.
func Filter[T any](seq iter.Seq[T], filter func(T) bool) func(func(T) bool) {
	return func(yield func(T) bool) {
		for v := range seq {
			if filter(v) {
				if !yield(v) {
					break
				}
			}
		}
	}
}

// Filter2 returns an iterator that filters elements from data returning only those
// that have a corresponding element in selectors that evaluates to True.
func Filter2[K, V any](seq iter.Seq2[K, V], filter func(K, V) bool) func(func(K, V) bool) {
	return func(yield func(K, V) bool) {
		for k, v := range seq {
			if filter(k, v) {
				if !yield(k, v) {
					break
				}
			}
		}
	}
}

// Without returns an iterator that yields the elements of seq except all occurrences of values.
// It preserves the order and duplicates of the remaining elements.
func Without[T comparable](seq iter.Seq[T], values ...T) func(func(T) bool) {
	excluded := sets.New(values...)
	return FilterFalse(seq, excluded.Contains)
}

// Zip is similar to Zip2, but it returns [iter.Seq2].
func Zip[K, V any](keys iter.Seq[K], values iter.Seq[V]) func(func(K, V) bool) {
	return func(yield func(K, V) bool) {
		next, stop := iter.Pull(values)
		defer stop()

		for k := range keys {
			v, ok := next()
			if !ok {
				break
			}
			if !yield(k, v) {
				break
			}
		}
	}
}

// ZipLongest make an iterator that aggregates elements from each of the iterables.
// If the iterables are of uneven length, missing values are filled-in with zero-values.
// Iteration continues until the longest iterable is exhausted.
func ZipLongest[K, V any](keys iter.Seq[K], values iter.Seq[V]) func(func(K, V) bool) {
	return func(yield func(K, V) bool) {
		nextK, stopK := iter.Pull(keys)
		defer stopK()
		nextV, stopV := iter.Pull(values)
		defer stopV()

		for {
			k, ok1 := nextK()
			v, ok2 := nextV()
			if !ok1 && !ok2 {
				break
			}
			if !ok1 {
				k = hi.Zero[K]()
			}
			if !ok2 {
				v = hi.Zero[V]()
			}
			if !yield(k, v) {
				break
			}
		}
	}
}

// Unzip is similar to Unzip2, but it accepts [iter.Seq2].
func Unzip[K, V any](seq iter.Seq2[K, V]) (func(func(K) bool), func(func(V) bool)) {
	s := Tee2(seq, 2)

	return func(yield func(K) bool) {
			for k, _ := range s[0] {
				if !yield(k) {
					break
				}
			}
		}, func(yield func(V) bool) {
			for _, v := range s[1] {
				if !yield(v) {
					break
				}
			}
		}
}

// GroupBy returns a map of slices, where each slice contains elements of seq grouped by the result of key.
func GroupBy[K comparable, V any](seq iter.Seq[V], key func(V) K) map[K][]V {
	m := make(map[K][]V)
	for v := range seq {
		k := key(v)
		m[k] = append(m[k], v)
	}
	return m
}

// Chunk returns an iterator that returns slices of length size from seq.
func Chunk[T any](seq iter.Seq[T], size int) func(func([]T) bool) {
	return func(yield func([]T) bool) {
		chunk := make([]T, 0, size)
		for v := range seq {
			chunk = append(chunk, v)
			if len(chunk) == size {
				if !yield(chunk) {
					break
				}
				chunk = chunk[:0]
			}
		}
		if len(chunk) > 0 {
			yield(chunk)
		}
	}
}

// FindIndex returns the zero-based position of the first element of seq that satisfies f.
// It returns -1 if no element satisfies f.
// It stops consuming seq once f returns true.
func FindIndex[T any](seq iter.Seq[T], f func(T) bool) int {
	var i int
	for v := range seq {
		if f(v) {
			return i
		}
		i++
	}
	return -1
}

// FindIndex2 returns the zero-based position of the first pair of seq that satisfies f.
// Note that it returns the position in the iteration order, not the key of the pair.
// It returns -1 if no pair satisfies f.
// It stops consuming seq once f returns true.
func FindIndex2[K, V any](seq iter.Seq2[K, V], f func(K, V) bool) int {
	var i int
	for k, v := range seq {
		if f(k, v) {
			return i
		}
		i++
	}
	return -1
}

// FindLastIndex returns the zero-based position of the last element of seq that satisfies f.
// It returns -1 if no element satisfies f.
// It consumes the whole of seq, so it never returns if seq is infinite.
func FindLastIndex[T any](seq iter.Seq[T], f func(T) bool) int {
	var i int
	last := -1
	for v := range seq {
		if f(v) {
			last = i
		}
		i++
	}
	return last
}

// FindLastIndex2 returns the zero-based position of the last pair of seq that satisfies f.
// Note that it returns the position in the iteration order, not the key of the pair.
// It returns -1 if no pair satisfies f.
// It consumes the whole of seq, so it never returns if seq is infinite.
func FindLastIndex2[K, V any](seq iter.Seq2[K, V], f func(K, V) bool) int {
	var i int
	last := -1
	for k, v := range seq {
		if f(k, v) {
			last = i
		}
		i++
	}
	return last
}

// FlatMap calls mapper for each element of seq and returns an iterator of all elements from the results.
// The results are flattened by one level.
func FlatMap[T1, T2 any](seq iter.Seq[T1], mapper func(T1) iter.Seq[T2]) iter.Seq[T2] {
	return func(yield func(T2) bool) {
		for v := range seq {
			for w := range mapper(v) {
				if !yield(w) {
					return
				}
			}
		}
	}
}

// FlatMap2 calls mapper for each pair of seq and returns an iterator of all pairs from the results.
// The results are flattened by one level.
func FlatMap2[K1, V1, K2, V2 any](seq iter.Seq2[K1, V1], mapper func(K1, V1) iter.Seq2[K2, V2]) iter.Seq2[K2, V2] {
	return func(yield func(K2, V2) bool) {
		for k1, v1 := range seq {
			for k2, v2 := range mapper(k1, v1) {
				if !yield(k2, v2) {
					return
				}
			}
		}
	}
}

// Flatten makes an iterator that returns all elements from the iterators in seqs.
// It flattens seqs by one level. It is equivalent to [ChainFromIterables].
func Flatten[T any](seqs iter.Seq[iter.Seq[T]]) iter.Seq[T] {
	return ChainFromIterables(seqs)
}

// Flatten2 makes an iterator that returns all pairs from the iterators in seqs.
// It flattens seqs by one level. It is equivalent to [ChainFromIterables2].
func Flatten2[K, V any](seqs iter.Seq[iter.Seq2[K, V]]) iter.Seq2[K, V] {
	return ChainFromIterables2(seqs)
}

// FromPairs returns a map made from the key-value pairs in seq.
// The first value of each pair is the key, and the second is the value.
// If seq has duplicate keys, the last one wins.
// It always returns a non-nil map.
func FromPairs[K comparable, V any](seq iter.Seq[tuple.Tuple2[K, V]]) map[K]V {
	return maps.Collect(KeyValues(seq))
}

// FromPairs2 returns a map made from the key-value pairs in seq.
// If seq has duplicate keys, the last one wins.
// It always returns a non-nil map. It is equivalent to [maps.Collect].
func FromPairs2[K comparable, V any](seq iter.Seq2[K, V]) map[K]V {
	return maps.Collect(seq)
}

// Head returns the first element of seq.
// It returns [optional.None] if seq is empty.
// It consumes at most one element of seq.
func Head[T any](seq iter.Seq[T]) optional.Optional[T] {
	for v := range seq {
		return optional.New(v)
	}
	return optional.None[T]()
}

// Head2 returns the first pair of seq.
// It returns [optional.None] if seq is empty.
// It consumes at most one pair of seq.
func Head2[K, V any](seq iter.Seq2[K, V]) optional.Optional[tuple.Tuple2[K, V]] {
	for k, v := range seq {
		return optional.New(tuple.New2(k, v))
	}
	return optional.None[tuple.Tuple2[K, V]]()
}

// IndexOf returns the zero-based position of the first element of seq that is equal to value.
// It returns -1 if seq does not contain value.
// It stops consuming seq once value is found.
// To search with a predicate, use [FindIndex].
func IndexOf[T comparable](seq iter.Seq[T], value T) int {
	return FindIndex(seq, func(v T) bool { return v == value })
}

// Intersection returns an iterator that yields unique values that are included in all of seqs.
// The order of the values is determined by their first occurrences in the first iterator.
// If no iterators are given, it yields nothing.
// Values that are not equal to themselves, such as NaN, are never included.
//
// When the iteration starts, it reads all iterators but the first to the end, so they must be finite.
// The first iterator is read lazily. The iteration stops early only when every value
// that is included in all of the other iterators has been yielded.
// If the first iterator is infinite and never yields one of those values, the iteration never ends.
func Intersection[T comparable](seqs ...iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		switch len(seqs) {
		case 0:
			return
		case 1:
			seen := make(map[T]struct{})
			for v := range seqs[0] {
				if _, ok := seen[v]; ok || v != v {
					continue
				}
				seen[v] = struct{}{}
				if !yield(v) {
					return
				}
			}
			return
		}

		// common is the set of values that are included in all of seqs[1:].
		common := make(map[T]struct{})
		for v := range seqs[1] {
			if v == v { // NaN can't be removed from the map.
				common[v] = struct{}{}
			}
		}
		for _, seq := range seqs[2:] {
			next := make(map[T]struct{})
			for v := range seq {
				if _, ok := common[v]; ok {
					next[v] = struct{}{}
				}
			}
			common = next
		}
		if len(common) == 0 {
			return
		}

		for v := range seqs[0] {
			if _, ok := common[v]; !ok {
				continue
			}
			delete(common, v) // yield each value only once.
			if !yield(v) || len(common) == 0 {
				return
			}
		}
	}
}

// Count counts the number of elements in the collection that compare equal to value.
func Count[T comparable](seq iter.Seq[T], value T) int {
	var count int
	for v := range seq {
		if v == value {
			count++
		}
	}
	return count
}

// CountBy counts the number of elements that counter returns true.
func CountBy[T any](seq iter.Seq[T], counter func(T) bool) int {
	var count int
	for v := range seq {
		if counter(v) {
			count++
		}
	}
	return count
}

// Any returns whether seq has value at least one.
func Any[T comparable](seq iter.Seq[T], value T) bool {
	for v := range seq {
		if v == value {
			return true
		}
	}
	return false
}

// Any2 returns whether seq has key-value pair at least one.
func Any2[K, V comparable](seq iter.Seq2[K, V], key K, value V) bool {
	for k, v := range seq {
		if k == key && v == value {
			return true
		}
	}
	return false
}

// AnyBy returns whether seq has an element for that f returns true.
func AnyBy[T any](seq iter.Seq[T], f func(T) bool) bool {
	for v := range seq {
		if f(v) {
			return true
		}
	}
	return false
}

// AnyBy2 returns whether seq has an element for that f returns true.
func AnyBy2[K, V any](seq iter.Seq2[K, V], f func(K, V) bool) bool {
	for k, v := range seq {
		if f(k, v) {
			return true
		}
	}
	return false
}

// All returns whether all elements of seq are value.
func All[T comparable](seq iter.Seq[T], value T) bool {
	for v := range seq {
		if v != value {
			return false
		}
	}
	return true
}

// All2 returns whether all elements of seq are key-value pair.
func All2[K, V comparable](seq iter.Seq2[K, V], key K, value V) bool {
	for k, v := range seq {
		if k != key || v != value {
			return false
		}
	}
	return true
}

// AllBy returns whether f returns true for all elements in seq.
func AllBy[T any](seq iter.Seq[T], f func(T) bool) bool {
	for v := range seq {
		if !f(v) {
			return false
		}
	}
	return true
}

// AllBy2 returns whether f returns true for all elements in seq.
func AllBy2[K, V any](seq iter.Seq2[K, V], f func(K, V) bool) bool {
	for k, v := range seq {
		if !f(k, v) {
			return false
		}
	}
	return true
}

// Max returns the maximum element of seq.
// It returns [optional.None] if seq is empty.
func Max[T cmp.Ordered](seq iter.Seq[T]) optional.Optional[T] {
	var m T
	var init bool
	for v := range seq {
		if !init {
			m = v
			init = true
			continue
		}
		m = max(m, v)
	}
	if !init {
		return optional.None[T]()
	}
	return optional.New(m)
}

// Min returns the minimum element of seq.
// It returns [optional.None] if seq is empty.
func Min[T cmp.Ordered](seq iter.Seq[T]) optional.Optional[T] {
	var m T
	var init bool
	for v := range seq {
		if !init {
			m = v
			init = true
			continue
		}
		m = min(m, v)
	}
	if !init {
		return optional.None[T]()
	}
	return optional.New(m)
}

// Shuffle returns a shuffled copy of seq.
func Shuffle[T any](seq iter.Seq[T]) []T {
	var s []T
	for v := range seq {
		s = append(s, v)
	}
	rand.Shuffle(len(s), func(i, j int) {
		s[i], s[j] = s[j], s[i]
	})
	return s
}

// Shuffle2 returns a shuffled copy of seq.
func Shuffle2[K, V any](seq iter.Seq2[K, V]) []tuple.Tuple2[K, V] {
	var s []tuple.Tuple2[K, V]
	for k, v := range seq {
		s = append(s, tuple.New2(k, v))
	}
	rand.Shuffle(len(s), func(i, j int) {
		s[i], s[j] = s[j], s[i]
	})
	return s
}

// Sample returns a random element from seq.
func Sample[T any](seq iter.Seq[T]) optional.Optional[T] {
	var i int
	var ret T
	for v := range seq {
		i++
		if rand.IntN(i) == 0 {
			ret = v
		}
	}
	if i == 0 {
		return optional.None[T]()
	}
	return optional.New(ret)
}

// Sample2 returns a random element from seq.
func Sample2[K, V any](seq iter.Seq2[K, V]) optional.Optional[tuple.Tuple2[K, V]] {
	var i int
	var ret tuple.Tuple2[K, V]
	for k, v := range seq {
		i++
		if rand.IntN(i) == 0 {
			ret = tuple.New2(k, v)
		}
	}
	if i == 0 {
		return optional.None[tuple.Tuple2[K, V]]()
	}
	return optional.New(ret)
}

// SampleN returns a random element from seq.
func SampleN[T any](seq iter.Seq[T], n int) []T {
	if n < 0 {
		panic("n must be positive")
	}
	ret := make([]T, 0, n)
	i := 0
	for v := range seq {
		j := rand.IntN(i + 1)
		if i < n {
			ret = append(ret, v)
			ret[i], ret[j] = ret[j], ret[i]
		} else if j < n {
			ret[j] = v
		}
		i++
	}
	return ret
}

// SampleN2 returns a random element from seq.
func SampleN2[K, V any](seq iter.Seq2[K, V], n int) []tuple.Tuple2[K, V] {
	if n < 0 {
		panic("n must be positive")
	}
	ret := make([]tuple.Tuple2[K, V], 0, n)
	i := 0
	for k, v := range seq {
		j := rand.IntN(i + 1)
		if i < n {
			ret = append(ret, tuple.New2(k, v))
			ret[i], ret[j] = ret[j], ret[i]
		} else if j < n {
			ret[j] = tuple.New2(k, v)
		}
		i++
	}
	return ret
}
