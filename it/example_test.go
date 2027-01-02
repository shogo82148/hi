package it_test

import (
	"fmt"
	"iter"

	"github.com/shogo82148/hi/it"
	"github.com/shogo82148/hi/tuple"
)

func ExampleCycle() {
	seq := it.Cycle(it.Range(3))

	i := 0
	for v := range seq {
		i++
		if i > 10 {
			break
		}
		fmt.Println(v)
	}

	// Output:
	// 0
	// 1
	// 2
	// 0
	// 1
	// 2
	// 0
	// 1
	// 2
	// 0
}

func ExampleCycle2() {
	seq := it.Cycle2(it.SliceIter([]string{"zero", "one", "two"}))

	i := 0
	for k, v := range seq {
		i++
		if i > 10 {
			break
		}
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 0: zero
	// 1: one
	// 2: two
	// 0: zero
	// 1: one
	// 2: two
	// 0: zero
	// 1: one
	// 2: two
	// 0: zero
}

func ExampleRange() {
	seq := it.Range(5)
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// 0
	// 1
	// 2
	// 3
	// 4
}

func ExampleSlice_startEnd() {
	seq := it.SliceValues([]string{"a", "b", "c", "d", "e", "f", "g"})
	seq = it.Slice(seq, 2, 4, 1)
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// c
	// d
}

func ExampleSlice_step() {
	seq := it.SliceValues([]string{"a", "b", "c", "d", "e", "f", "g"})
	seq = it.Slice(seq, 0, -1, 2)
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// a
	// c
	// e
	// g
}

func ExampleSlice2_startEnd() {
	seq := it.SliceIter([]string{"a", "b", "c", "d", "e", "f", "g"})
	seq = it.Slice2(seq, 2, 4, 1)
	for i, v := range seq {
		fmt.Printf("%d: %s\n", i, v)
	}

	// Output:
	// 2: c
	// 3: d
}

func ExampleSlice2_step() {
	seq := it.SliceIter([]string{"a", "b", "c", "d", "e", "f", "g"})
	seq = it.Slice2(seq, 0, -1, 2)
	for i, v := range seq {
		fmt.Printf("%d: %s\n", i, v)
	}

	// Output:
	// 0: a
	// 2: c
	// 4: e
	// 6: g
}

func ExampleChain() {
	seq := it.Chain(it.Range(3), it.Range(3))
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// 0
	// 1
	// 2
	// 0
	// 1
	// 2
}

func ExampleChainFromIterables() {
	seq := func(yield func(seq iter.Seq[int]) bool) {
		if !yield(it.Range(3)) {
			return
		}
		if !yield(it.Range(3)) {
			return
		}
	}
	for v := range it.ChainFromIterables(seq) {
		fmt.Println(v)
	}

	// Output:
	// 0
	// 1
	// 2
	// 0
	// 1
	// 2
}

func ExampleChain2() {
	seq := it.Chain2(
		it.SliceIter([]string{"zero", "one", "two"}),
		it.SliceIter([]string{"null", "eins", "zwei"}),
	)
	for i, v := range seq {
		fmt.Printf("%d: %s\n", i, v)
	}

	// Output:
	// 0: zero
	// 1: one
	// 2: two
	// 0: null
	// 1: eins
	// 2: zwei
}

func ExampleChainFromIterables2() {
	seq := func(yield func(seq iter.Seq2[int, string]) bool) {
		if !yield(it.SliceIter([]string{"zero", "one", "two"})) {
			return
		}
		if !yield(it.SliceIter([]string{"null", "eins", "zwei"})) {
			return
		}
	}
	for i, v := range it.ChainFromIterables2(seq) {
		fmt.Printf("%d: %s\n", i, v)
	}

	// Output:
	// 0: zero
	// 1: one
	// 2: two
	// 0: null
	// 1: eins
	// 2: zwei
}

func ExampleCompress() {
	seq := it.Compress(it.Range(5), it.SliceValues([]bool{true, false, true, false, true}))
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// 0
	// 2
	// 4
}

func ExampleCompress2() {
	seq := it.Compress2(it.SliceIter([]string{"zero", "one", "two"}), it.SliceValues([]bool{true, false, true}))
	for k, v := range seq {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 0: zero
	// 2: two
}

func ExampleDrop() {
	for v := range it.Drop(it.Range(5), 2) {
		fmt.Println(v)
	}

	// Output:
	// 2
	// 3
	// 4
}

func ExampleDrop2() {
	for k, v := range it.Drop2(it.SliceIter([]string{"zero", "one", "two"}), 1) {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 1: one
	// 2: two
}

func ExampleDropRight() {
	for v := range it.DropRight(it.Range(5), 2) {
		fmt.Println(v)
	}

	// Output:
	// 0
	// 1
	// 2
}

func ExampleDropRight2() {
	for k, v := range it.DropRight2(it.SliceIter([]string{"zero", "one", "two"}), 1) {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 0: zero
	// 1: one
}

func ExampleDropRightWhile() {
	seq := it.DropRightWhile(
		it.SliceValues([]int{1, 4, 6, 4, 1}),
		func(v int) bool { return v < 5 },
	)
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// 1
	// 4
	// 6
}

func ExampleDropRightWhile2() {
	seq := it.DropRightWhile2(
		it.SliceIter([]int{1, 4, 6, 4, 1}),
		func(_, v int) bool { return v < 5 },
	)
	for k, v := range seq {
		fmt.Printf("%d: %d\n", k, v)
	}

	// Output:
	// 0: 1
	// 1: 4
	// 2: 6
}

func ExampleDropWhile() {
	seq := it.DropWhile(
		it.SliceValues([]int{1, 4, 6, 4, 1}),
		func(v int) bool { return v < 5 },
	)
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// 6
	// 4
	// 1
}

func ExampleDropWhile2() {
	seq := it.DropWhile2(
		it.SliceIter([]int{1, 4, 6, 4, 1}),
		func(_, v int) bool { return v < 5 },
	)
	for k, v := range seq {
		fmt.Printf("%d: %d\n", k, v)
	}

	// Output:
	// 2: 6
	// 3: 4
	// 4: 1
}

func ExampleFilterFalse() {
	seq := it.FilterFalse(
		it.SliceValues([]int{1, 4, 6, 4, 1}),
		func(v int) bool { return v < 5 },
	)
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// 6
}

func ExampleFilterFalse2() {
	seq := it.FilterFalse2(
		it.SliceIter([]int{1, 4, 6, 4, 1}),
		func(_, v int) bool { return v < 5 },
	)
	for k, v := range seq {
		fmt.Printf("%d: %d\n", k, v)
	}

	// Output:
	// 2: 6
}

func ExamplePairwise() {
	seq := it.Pairwise(it.Range(5))
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// (0, 1)
	// (1, 2)
	// (2, 3)
	// (3, 4)
}

func ExamplePairwise2() {
	seq := it.Pairwise2(it.SliceIter([]string{"zero", "one", "two"}))
	for k, v := range seq {
		fmt.Printf("%s: %s\n", k, v)
	}

	// Output:
	// (0, 1): (zero, one)
	// (1, 2): (one, two)
}

func ExampleTakeWhile() {
	seq := it.TakeWhile(
		it.SliceValues([]int{1, 4, 6, 4, 1}),
		func(v int) bool { return v < 5 },
	)
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// 1
	// 4
}

func ExampleTakeWhile2() {
	seq := it.TakeWhile2(
		it.SliceIter([]int{1, 4, 6, 4, 1}),
		func(_, v int) bool { return v < 5 },
	)
	for k, v := range seq {
		fmt.Printf("%d: %d\n", k, v)
	}

	// Output:
	// 0: 1
	// 1: 4
}

func ExampleTee() {
	seq := it.Tee(it.Range(3), 2)
	for v := range seq[0] {
		fmt.Println(v)
	}
	for v := range seq[1] {
		fmt.Println(v)
	}

	// Output:
	// 0
	// 1
	// 2
	// 0
	// 1
	// 2
}

func ExampleTee2() {
	seq := it.Tee2(it.SliceIter([]string{"zero", "one", "two"}), 2)
	for i, v := range seq[0] {
		fmt.Printf("%d: %s\n", i, v)
	}
	for i, v := range seq[1] {
		fmt.Printf("%d: %s\n", i, v)
	}

	// Output:
	// 0: zero
	// 1: one
	// 2: two
	// 0: zero
	// 1: one
	// 2: two
}

func ExampleSliceIter() {
	seq := it.SliceIter([]string{"a", "b", "c"})
	for i, v := range seq {
		fmt.Printf("%d: %s\n", i, v)
	}

	// Output:
	// 0: a
	// 1: b
	// 2: c
}

func ExampleSliceValues() {
	seq := it.SliceValues([]string{"a", "b", "c"})
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// a
	// b
	// c
}

func ExampleMapIter() {
	seq := it.MapIter(map[string]int{"a": 1, "b": 2, "c": 3})
	for k, v := range seq {
		fmt.Printf("%s: %d\n", k, v)
	}

	// Unordered output:
	// a: 1
	// b: 2
	// c: 3
}

func ExampleMapKeys() {
	seq := it.MapKeys(map[string]int{"a": 1, "b": 2, "c": 3})
	for v := range seq {
		fmt.Println(v)
	}

	// Unordered output:
	// a
	// b
	// c
}

func ExampleMapValues() {
	seq := it.MapValues(map[string]int{"a": 1, "b": 2, "c": 3})
	for v := range seq {
		fmt.Println(v)
	}
	// Unordered output:
	// 1
	// 2
	// 3
}

func ExampleChanValues() {
	ch := make(chan string, 3)
	ch <- "a"
	ch <- "b"
	ch <- "c"
	close(ch)

	seq := it.ChanValues(ch)
	for v := range seq {
		fmt.Println(v)
	}
	// Unordered output:
	// a
	// b
	// c
}

func ExampleEnumerate() {
	seq := it.Enumerate(it.SliceValues([]string{"a", "b", "c"}))
	for k, v := range seq {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 0: a
	// 1: b
	// 2: c
}

func ExampleKeyValues() {
	seq := it.SliceValues([]tuple.Tuple2[int, string]{
		tuple.New2(0, "a"),
		tuple.New2(1, "b"),
		tuple.New2(2, "c"),
	})
	for k, v := range it.KeyValues(seq) {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 0: a
	// 1: b
	// 2: c
}

func ExampleZip() {
	seq := it.Zip(it.Range(5), it.SliceValues([]string{"a", "b", "c"}))
	for k, v := range seq {
		fmt.Printf("(%d, %s)\n", k, v)
	}

	// Output:
	// (0, a)
	// (1, b)
	// (2, c)
}

func ExampleZipLongest() {
	seq := it.ZipLongest(it.Range(5), it.SliceValues([]string{"a", "b", "c"}))
	for k, v := range seq {
		fmt.Printf("(%d, %s)\n", k, v)
	}

	// Output:
	// (0, a)
	// (1, b)
	// (2, c)
	// (3, )
	// (4, )
}

func ExampleZip2() {
	seq := it.Zip2(it.Range(5), it.SliceValues([]string{"a", "b", "c"}))
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// (0, a)
	// (1, b)
	// (2, c)
}

func ExampleUnzip() {
	seq1, seq2 := it.Unzip(it.SliceIter([]string{"a", "b", "c"}))

	for v := range seq1 {
		fmt.Println(v)
	}
	for v := range seq2 {
		fmt.Println(v)
	}

	// Output:
	// 0
	// 1
	// 2
	// a
	// b
	// c
}

func ExampleUnzip2() {
	seq1, seq2 := it.Unzip2(it.SliceValues([]tuple.Tuple2[int, string]{
		tuple.New2(0, "a"),
		tuple.New2(1, "b"),
		tuple.New2(2, "c"),
	}))

	for v := range seq1 {
		fmt.Println(v)
	}
	for v := range seq2 {
		fmt.Println(v)
	}

	// Output:
	// 0
	// 1
	// 2
	// a
	// b
	// c
}

func ExampleMap() {
	seq := it.Map(it.Range(5), func(v int) string {
		return fmt.Sprintf("(%d)", v)
	})
	for v := range seq {
		fmt.Println(v)
	}

	// Output:
	// (0)
	// (1)
	// (2)
	// (3)
	// (4)
}

func ExampleMap2() {
	in := it.SliceIter([]string{"a", "b", "c"})
	seq := it.Map2(in, func(i int, v string) (int, string) {
		return i, fmt.Sprintf("(%s)", v)
	})
	for i, v := range seq {
		fmt.Printf("%d: %s\n", i, v)
	}

	// Output:
	// 0: (a)
	// 1: (b)
	// 2: (c)
}

func ExampleFilter() {
	seq := it.Filter(it.Range(5), func(v int) bool {
		return v%2 == 0
	})
	for v := range seq {
		fmt.Println(v)
	}
	// Output:
	// 0
	// 2
	// 4
}

func ExampleWithout() {
	seq := it.Without(it.SliceValues([]int{2, 1, 3, 2, 4, 3}), 1, 2)
	for v := range seq {
		fmt.Println(v)
	}
	// Output:
	// 3
	// 4
	// 3
}

func ExampleGroupBy() {
	seq := it.GroupBy(it.Range(5), func(v int) int {
		return v % 2
	})
	for k, v := range seq {
		fmt.Printf("%d: %v\n", k, v)
	}
	// Unordered output:
	// 0: [0 2 4]
	// 1: [1 3]
}

func ExampleChunk() {
	seq := it.Chunk(it.Range(5), 2)
	for v := range seq {
		fmt.Println(v)
	}
	// Output:
	// [0 1]
	// [2 3]
	// [4]
}

func ExampleFindIndex() {
	seq := it.SliceValues([]int{1, 4, 6, 4, 1})
	fmt.Println(it.FindIndex(seq, func(v int) bool { return v > 3 }))
	fmt.Println(it.FindIndex(seq, func(v int) bool { return v > 6 }))
	// Output:
	// 1
	// -1
}

func ExampleFindIndex2() {
	// FindIndex2 returns the position in the iteration order, not the key.
	seq := it.Zip(
		it.SliceValues([]string{"apple", "banana", "cherry"}),
		it.SliceValues([]int{100, 200, 300}),
	)
	fmt.Println(it.FindIndex2(seq, func(_ string, v int) bool { return v > 100 }))
	fmt.Println(it.FindIndex2(seq, func(k string, _ int) bool { return k == "grape" }))
	// Output:
	// 1
	// -1
}

func ExampleFindLastIndex() {
	seq := it.SliceValues([]int{1, 4, 6, 4, 1})
	fmt.Println(it.FindLastIndex(seq, func(v int) bool { return v > 3 }))
	fmt.Println(it.FindLastIndex(seq, func(v int) bool { return v > 6 }))
	// Output:
	// 3
	// -1
}

func ExampleFindLastIndex2() {
	// FindLastIndex2 returns the position in the iteration order, not the key.
	seq := it.Zip(
		it.SliceValues([]string{"apple", "banana", "cherry"}),
		it.SliceValues([]int{100, 200, 300}),
	)
	fmt.Println(it.FindLastIndex2(seq, func(_ string, v int) bool { return v < 300 }))
	fmt.Println(it.FindLastIndex2(seq, func(k string, _ int) bool { return k == "grape" }))
	// Output:
	// 1
	// -1
}

func ExampleFlatMap() {
	seq := it.FlatMap(it.SliceValues([]int{1, 2, 3}), func(v int) iter.Seq[int] {
		return it.RepeatN(v, v)
	})
	for v := range seq {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
	// 2
	// 3
	// 3
	// 3
}

func ExampleFlatMap2() {
	seq := it.FlatMap2(
		it.SliceIter([][]string{{"zero", "null"}, {"one", "eins"}}),
		func(i int, names []string) iter.Seq2[int, string] {
			return it.Zip(it.Repeat(i), it.SliceValues(names))
		},
	)
	for i, v := range seq {
		fmt.Printf("%d: %s\n", i, v)
	}
	// Output:
	// 0: zero
	// 0: null
	// 1: one
	// 1: eins
}

func ExampleFlatten() {
	seq := it.SliceValues([]iter.Seq[int]{it.Range(2), it.Range(3)})
	for v := range it.Flatten(seq) {
		fmt.Println(v)
	}
	// Output:
	// 0
	// 1
	// 0
	// 1
	// 2
}

func ExampleFlatten2() {
	seq := it.SliceValues([]iter.Seq2[int, string]{
		it.SliceIter([]string{"zero", "one"}),
		it.SliceIter([]string{"null", "eins"}),
	})
	for i, v := range it.Flatten2(seq) {
		fmt.Printf("%d: %s\n", i, v)
	}
	// Output:
	// 0: zero
	// 1: one
	// 0: null
	// 1: eins
}

func ExampleFromPairs() {
	m := it.FromPairs(it.SliceValues([]tuple.Tuple2[string, int]{
		tuple.New2("one", 1),
		tuple.New2("two", 2),
	}))
	fmt.Println(m)
	// Output:
	// map[one:1 two:2]
}

func ExampleFromPairs2() {
	m := it.FromPairs2(it.SliceIter([]string{"zero", "one", "two"}))
	fmt.Println(m)
	// Output:
	// map[0:zero 1:one 2:two]
}

func ExampleHead() {
	fmt.Println(it.Head(it.SliceValues([]int{1, 2, 3})).Get())
	fmt.Println(it.Head(it.SliceValues([]int{})).Valid())
	// Output:
	// 1
	// false
}

func ExampleHead2() {
	head := it.Head2(it.SliceIter([]string{"zero", "one", "two"})).Get()
	fmt.Println(head.V1, head.V2)
	fmt.Println(it.Head2(it.SliceIter([]string{})).Valid())
	// Output:
	// 0 zero
	// false
}

func ExampleIndexOf() {
	fmt.Println(it.IndexOf(it.SliceValues([]int{1, 2, 1, 2}), 2))
	fmt.Println(it.IndexOf(it.SliceValues([]int{1, 2, 1, 2}), 3))
	// Output:
	// 1
	// -1
}

func ExampleInitial() {
	for v := range it.Initial(it.SliceValues([]int{1, 2, 3})) {
		fmt.Println(v)
	}

	// Output:
	// 1
	// 2
}

func ExampleInitial2() {
	for k, v := range it.Initial2(it.SliceIter([]string{"zero", "one", "two"})) {
		fmt.Printf("%d: %s\n", k, v)
	}

	// Output:
	// 0: zero
	// 1: one
}

func ExampleIntersection() {
	a := it.SliceValues([]int{3, 2, 1, 2})
	b := it.SliceValues([]int{2, 3, 4})
	for v := range it.Intersection(a, b) {
		fmt.Println(v)
	}

	// Output:
	// 3
	// 2
}

func ExampleCount() {
	fmt.Println(it.Count(it.Range(5), 3))
	// Output:
	// 1
}

func ExampleCountBy() {
	fmt.Println(it.CountBy(it.Range(5), func(v int) bool { return v%2 == 0 }))
	// Output:
	// 3
}

func ExampleAny() {
	fmt.Println(it.Any(it.Range(5), 4))
	fmt.Println(it.Any(it.Range(5), 5))
	// Output:
	// true
	// false
}

func ExampleAny2() {
	m := map[int]string{0: "0", 1: "1", 2: "2", 3: "3", 4: "4"}
	fmt.Println(it.Any2(it.MapIter(m), 1, "1"))
	fmt.Println(it.Any2(it.MapIter(m), 1, "2"))
	// Output:
	// true
	// false
}

func ExampleAnyBy() {
	fmt.Println(it.AnyBy(it.Range(5), func(v int) bool { return v > 3 }))
	fmt.Println(it.AnyBy(it.Range(5), func(v int) bool { return v > 5 }))
	// Output:
	// true
	// false
}

func ExampleAnyBy2() {
	m := map[int]string{0: "0", 1: "1", 2: "2", 3: "3", 4: "4"}
	fmt.Println(it.AnyBy2(it.MapIter(m), func(_ int, v string) bool { return v == "1" }))
	fmt.Println(it.AnyBy2(it.MapIter(m), func(_ int, v string) bool { return v == "5" }))
	// Output:
	// true
	// false
}

func ExampleAll() {
	fmt.Println(it.All(it.Range(1), 0))
	fmt.Println(it.All(it.Range(5), 0))
	// Output:
	// true
	// false
}

func ExampleAll2() {
	m := map[int]string{0: "0"}
	fmt.Println(it.All2(it.MapIter(m), 0, "0"))
	fmt.Println(it.All2(it.MapIter(m), 0, "1"))
	// Output:
	// true
	// false
}

func ExampleAllBy() {
	fmt.Println(it.AllBy(it.Range(5), func(v int) bool { return v < 5 }))
	fmt.Println(it.AllBy(it.Range(5), func(v int) bool { return v < 4 }))
	// Output:
	// true
	// false
}

func ExampleAllBy2() {
	m := map[int]string{0: "0", 1: "1", 2: "2", 3: "3", 4: "4"}
	fmt.Println(it.AllBy2(it.MapIter(m), func(_ int, v string) bool { return v < "5" }))
	fmt.Println(it.AllBy2(it.MapIter(m), func(_ int, v string) bool { return v < "4" }))
	// Output:
	// true
	// false
}

func ExampleMax() {
	max := it.Max(it.SliceValues([]int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5}))
	fmt.Println(max.GetOrZero())
	// Output:
	// 9
}

func ExampleMin() {
	min := it.Min(it.SliceValues([]int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5}))
	fmt.Println(min.GetOrZero())
	// Output:
	// 1
}

func ExampleShuffle() {
	slice := it.Shuffle(it.Range(5))
	for _, v := range slice {
		fmt.Println(v)
	}
	// Unordered output:
	// 0
	// 1
	// 2
	// 3
	// 4
}

func ExampleShuffle2() {
	slice := it.Shuffle2(it.SliceIter([]string{"zero", "one", "two"}))
	for _, v := range slice {
		fmt.Println(v)
	}
	// Unordered output:
	// (0, zero)
	// (1, one)
	// (2, two)
}
