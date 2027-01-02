package it

import (
	"iter"
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/shogo82148/hi/optional"
	"github.com/shogo82148/hi/tuple"
)

func TestAppend(t *testing.T) {
	seq := func(yield func(int) bool) {
		for i := range 10 {
			if !yield(i) {
				break
			}
		}
	}
	got := Append([]int{}, seq)
	want := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestKeys(t *testing.T) {
	seq := MapIter(map[int]string{0: "0", 1: "1", 2: "2", 3: "3", 4: "4"})

	got := Append([]int{}, Keys(seq))
	slices.Sort(got)
	want := []int{0, 1, 2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestValues(t *testing.T) {
	seq := MapIter(map[int]string{0: "0", 1: "1", 2: "2", 3: "3", 4: "4"})

	got := Append([]string{}, Values(seq))
	slices.Sort(got)
	want := []string{"0", "1", "2", "3", "4"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFilter(t *testing.T) {
	seq := Filter(
		Range(10),
		func(v int) bool { return v%2 != 0 },
	)
	got := Append(make([]int, 0, 5), seq)
	want := []int{1, 3, 5, 7, 9}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFilter2(t *testing.T) {
	seq := Filter2(
		SliceIter([]string{"0", "1", "2", "3", "4"}),
		func(k int, v string) bool { return k%2 != 0 },
	)
	got := make([]string, 0, 5)
	for _, v := range seq {
		got = append(got, v)
	}
	want := []string{"1", "3"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWithout(t *testing.T) {
	input := []int{2, 1, 3, 2, 4, 3}
	for _, tt := range []struct {
		values []int
		want   []int
	}{
		{[]int{1, 2, 2}, []int{3, 4, 3}},
		{[]int{1, 2, 3, 4}, nil},
		{[]int{5}, input},
		{nil, input},
	} {
		seq := Without(SliceValues(input), tt.values...)
		// The iterator must be reusable.
		for range 2 {
			got := slices.Collect(seq)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Without(%v, %v) = %v, want %v", input, tt.values, got, tt.want)
			}
		}
	}
}

func TestWithout_Break(t *testing.T) {
	var got []int
	// Cycle is infinite, so this also checks that Without is lazy.
	for v := range Without(Cycle(Range(3)), 1) {
		got = append(got, v)
		if len(got) == 3 {
			break
		}
	}
	want := []int{0, 2, 0}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUnzip(t *testing.T) {
	keys, values := Unzip(SliceIter([]string{"0", "1", "2", "3", "4"}))

	nextKey, stopKey := iter.Pull(keys)
	defer stopKey()
	nextValue, stopValue := iter.Pull(values)
	defer stopValue()

	keysGot := make([]int, 0, 5)
	valuesGot := make([]string, 0, 5)
	for {
		k, ok := nextKey()
		if !ok {
			break
		}
		v, ok := nextValue()
		if !ok {
			break
		}

		keysGot = append(keysGot, k)
		valuesGot = append(valuesGot, v)
	}

	keysWant := []int{0, 1, 2, 3, 4}
	valuesWant := []string{"0", "1", "2", "3", "4"}
	if !reflect.DeepEqual(keysGot, keysWant) {
		t.Errorf("got %v, want %v", keysGot, keysWant)
	}
	if !reflect.DeepEqual(valuesGot, valuesWant) {
		t.Errorf("got %v, want %v", valuesGot, valuesWant)
	}
}

func TestMax_Nan(t *testing.T) {
	input := []float64{
		0, 1, 2, math.NaN(), 4, 5,
	}
	result := Max(SliceValues(input))
	if !result.Valid() {
		t.Errorf("Max(%v) = %t, want %t", input, result.Valid(), true)
	}
	got := result.Get()
	if !math.IsNaN(got) {
		t.Errorf("Max(%v) = %f, want NaN", input, got)
	}
}

func TestSample(t *testing.T) {
	seq := SliceValues([]int{1, 2, 3, 4, 5})
	count := make([]int, 6)
	for range 100 {
		ret := Sample(seq)
		if !ret.Valid() {
			t.Errorf("Sample() = %t, want %t", ret.Valid(), true)
		}
		got := ret.Get()
		if got < 1 || got > 5 {
			t.Errorf("Sample() = %d, want 1 <= x <= 5", got)
		}
		count[got]++
	}
	for i := 1; i <= 5; i++ {
		t.Logf("count[%d] = %d", i, count[i])
	}
}

func TestSample2(t *testing.T) {
	slice := []string{"zero", "one", "two", "three", "four"}
	seq := SliceIter(slice)
	count := make([]int, 5)
	for range 100 {
		ret := Sample2(seq)
		if !ret.Valid() {
			t.Errorf("Sample2() = %t, want %t", ret.Valid(), true)
		}
		got := ret.Get()
		if got.V1 < 0 || got.V1 > 4 {
			t.Errorf("Sample2() = %d, want 0 <= x <= 4", got.V1)
		}
		if got.V2 != slice[got.V1] {
			t.Errorf("Sample2() = %s, want %s", got.V2, slice[got.V1])
		}
		count[got.V1]++
	}

	for i := range 5 {
		t.Logf("count[%d] = %d", i, count[i])
	}
}

func TestSampleN(t *testing.T) {
	seq := SliceValues([]int{1, 2, 3, 4, 5})
	for range 100 {
		ret := SampleN(seq, 3)
		if len(ret) != 3 {
			t.Errorf("SampleN() = %d, want 3", len(ret))
		}
		for _, v := range ret {
			if v < 1 || v > 5 {
				t.Errorf("SampleN() = %d, want 1 <= x <= 5", v)
			}
		}
	}
}

func TestSampleN2(t *testing.T) {
	slice := []string{"zero", "one", "two", "three", "four"}
	seq := SliceIter(slice)
	for range 100 {
		ret := SampleN2(seq, 3)
		if len(ret) != 3 {
			t.Errorf("SampleN2() = %d, want 3", len(ret))
		}
		for _, v := range ret {
			if v.V1 < 0 || v.V1 > 4 {
				t.Errorf("SampleN2() = %d, want 0 <= x <= 4", v.V1)
			}
			if v.V2 != slice[v.V1] {
				t.Errorf("SampleN2() = %s, want %s", v.V2, slice[v.V1])
			}
		}
	}
}

func TestFindIndex(t *testing.T) {
	for _, tt := range []struct {
		input []int
		want  int
	}{
		{[]int{5, 1, 6}, 0},
		{[]int{1, 5, 6}, 1},
		{[]int{1, 2, 5}, 2},
		{[]int{1, 2, 3}, -1},
		{[]int{}, -1},
		{nil, -1},
	} {
		got := FindIndex(SliceValues(tt.input), func(v int) bool { return v >= 5 })
		if got != tt.want {
			t.Errorf("FindIndex(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestFindIndex_Infinite(t *testing.T) {
	// Cycle is infinite, so this checks that FindIndex stops at the first match.
	got := FindIndex(Cycle(Range(3)), func(v int) bool { return v == 2 })
	if got != 2 {
		t.Errorf("got %d, want 2", got)
	}
}

func TestFindIndex2(t *testing.T) {
	for _, tt := range []struct {
		input []int
		want  int
	}{
		{[]int{5, 1, 6}, 0},
		{[]int{1, 5, 6}, 1},
		{[]int{1, 2, 5}, 2},
		{[]int{1, 2, 3}, -1},
		{[]int{}, -1},
		{nil, -1},
	} {
		// Use keys that differ from the positions.
		seq := Map2(SliceIter(tt.input), func(i, v int) (int, int) { return i + 100, v })
		got := FindIndex2(seq, func(k, v int) bool { return k >= 100 && v >= 5 })
		if got != tt.want {
			t.Errorf("FindIndex2(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestFindIndex2_Infinite(t *testing.T) {
	// Cycle2 is infinite, so this checks that FindIndex2 stops at the first match.
	seq := Cycle2(SliceIter([]string{"a", "b", "c"}))
	got := FindIndex2(seq, func(k int, v string) bool { return k == 2 && v == "c" })
	if got != 2 {
		t.Errorf("got %d, want 2", got)
	}
}

func TestFindLastIndex(t *testing.T) {
	for _, tt := range []struct {
		input []int
		want  int
	}{
		{[]int{5, 1, 6}, 2},
		{[]int{5, 6, 1}, 1},
		{[]int{5, 1, 2}, 0},
		{[]int{1, 2, 3}, -1},
		{[]int{}, -1},
		{nil, -1},
	} {
		got := FindLastIndex(SliceValues(tt.input), func(v int) bool { return v >= 5 })
		if got != tt.want {
			t.Errorf("FindLastIndex(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestFindLastIndex2(t *testing.T) {
	for _, tt := range []struct {
		input []int
		want  int
	}{
		{[]int{5, 1, 6}, 2},
		{[]int{5, 6, 1}, 1},
		{[]int{5, 1, 2}, 0},
		{[]int{1, 2, 3}, -1},
		{[]int{}, -1},
		{nil, -1},
	} {
		// Use keys that differ from the positions.
		seq := Map2(SliceIter(tt.input), func(i, v int) (int, int) { return i + 100, v })
		got := FindLastIndex2(seq, func(k, v int) bool { return k >= 100 && v >= 5 })
		if got != tt.want {
			t.Errorf("FindLastIndex2(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestFlatMap(t *testing.T) {
	var calls int
	seq := FlatMap(SliceValues([]int{2, 0, 3}), func(v int) iter.Seq[int] {
		calls++
		return Range(v)
	})
	if got, want := slices.Collect(seq), []int{0, 1, 0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// The mapper must not be called after the iteration is stopped.
	calls = 0
	var got []int
	for v := range seq {
		got = append(got, v)
		if v == 1 {
			break
		}
	}
	if want := []int{0, 1}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if calls != 1 {
		t.Errorf("the mapper is called %d times, want 1", calls)
	}
}

func TestFlatMap2(t *testing.T) {
	var calls int
	seq := FlatMap2(SliceIter([]string{"a", "b", "c"}), func(i int, v string) iter.Seq2[string, int] {
		calls++
		return func(yield func(string, int) bool) {
			for j := range i {
				if !yield(v, j) {
					return
				}
			}
		}
	})
	var got []tuple.Tuple2[string, int]
	for k, v := range seq {
		got = append(got, tuple.New2(k, v))
	}
	want := []tuple.Tuple2[string, int]{
		tuple.New2("b", 0),
		tuple.New2("c", 0),
		tuple.New2("c", 1),
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// The mapper must not be called after the iteration is stopped.
	calls = 0
	for range seq {
		break
	}
	if calls != 2 {
		t.Errorf("the mapper is called %d times, want 2", calls)
	}
}

func TestFlatten(t *testing.T) {
	seq := Flatten(SliceValues([]iter.Seq[int]{
		SliceValues([]int{1, 2}),
		SliceValues([]int{}),
		SliceValues([]int{3, 4}),
	}))
	if got, want := slices.Collect(seq), []int{1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// The iteration can be stopped in the middle.
	var got []int
	for v := range seq {
		got = append(got, v)
		if v == 3 {
			break
		}
	}
	if want := []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFlatten2(t *testing.T) {
	seq := Flatten2(SliceValues([]iter.Seq2[int, string]{
		SliceIter([]string{"zero", "one"}),
		SliceIter([]string{}),
		SliceIter([]string{"null"}),
	}))
	var got []tuple.Tuple2[int, string]
	for k, v := range seq {
		got = append(got, tuple.New2(k, v))
	}
	want := []tuple.Tuple2[int, string]{
		tuple.New2(0, "zero"),
		tuple.New2(1, "one"),
		tuple.New2(0, "null"),
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFromPairs(t *testing.T) {
	for _, tt := range []struct {
		input []tuple.Tuple2[string, int]
		want  map[string]int
	}{
		{
			[]tuple.Tuple2[string, int]{tuple.New2("a", 1), tuple.New2("b", 2)},
			map[string]int{"a": 1, "b": 2},
		},
		// The last value wins for duplicate keys.
		{
			[]tuple.Tuple2[string, int]{tuple.New2("a", 1), tuple.New2("b", 2), tuple.New2("a", 3)},
			map[string]int{"a": 3, "b": 2},
		},
		{nil, map[string]int{}},
	} {
		got := FromPairs(slices.Values(tt.input))
		if got == nil {
			t.Errorf("FromPairs(%v) = nil, want a non-nil map", tt.input)
		}
		if !maps.Equal(got, tt.want) {
			t.Errorf("FromPairs(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestFromPairs2(t *testing.T) {
	for _, tt := range []struct {
		keys   []string
		values []int
		want   map[string]int
	}{
		{[]string{"a", "b"}, []int{1, 2}, map[string]int{"a": 1, "b": 2}},
		// The last value wins for duplicate keys.
		{[]string{"a", "b", "a"}, []int{1, 2, 3}, map[string]int{"a": 3, "b": 2}},
		{nil, nil, map[string]int{}},
	} {
		got := FromPairs2(Zip(slices.Values(tt.keys), slices.Values(tt.values)))
		if got == nil {
			t.Errorf("FromPairs2(%v, %v) = nil, want a non-nil map", tt.keys, tt.values)
		}
		if !maps.Equal(got, tt.want) {
			t.Errorf("FromPairs2(%v, %v) = %v, want %v", tt.keys, tt.values, got, tt.want)
		}
	}
}

func TestHead(t *testing.T) {
	for _, tt := range []struct {
		input []int
		want  optional.Optional[int]
	}{
		{[]int{1, 2, 3}, optional.New(1)},
		{[]int{0}, optional.New(0)},
		{[]int{}, optional.None[int]()},
		{nil, optional.None[int]()},
	} {
		if got := Head(SliceValues(tt.input)); got != tt.want {
			t.Errorf("Head(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestHead_Infinite(t *testing.T) {
	var count int
	seq := func(yield func(int) bool) {
		for {
			count++
			if !yield(count) {
				return
			}
		}
	}
	if got, want := Head(seq), optional.New(1); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if count != 1 {
		t.Errorf("consumed %d elements, want 1", count)
	}
}

func TestHead2(t *testing.T) {
	for _, tt := range []struct {
		input []string
		want  optional.Optional[tuple.Tuple2[int, string]]
	}{
		{[]string{"a", "b"}, optional.New(tuple.New2(0, "a"))},
		{[]string{""}, optional.New(tuple.New2(0, ""))},
		{[]string{}, optional.None[tuple.Tuple2[int, string]]()},
		{nil, optional.None[tuple.Tuple2[int, string]]()},
	} {
		if got := Head2(SliceIter(tt.input)); got != tt.want {
			t.Errorf("Head2(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestHead2_Infinite(t *testing.T) {
	var count int
	seq := func(yield func(int, int) bool) {
		for {
			count++
			if !yield(count, count*10) {
				return
			}
		}
	}
	if got, want := Head2(seq), optional.New(tuple.New2(1, 10)); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if count != 1 {
		t.Errorf("consumed %d pairs, want 1", count)
	}
}

func TestIndexOf(t *testing.T) {
	for _, tt := range []struct {
		input []int
		value int
		want  int
	}{
		{[]int{1, 2, 3}, 1, 0},
		{[]int{1, 2, 3}, 3, 2},
		{[]int{1, 2, 1, 2}, 2, 1},
		{[]int{1, 2, 3}, 4, -1},
		{[]int{}, 0, -1},
		{nil, 0, -1},
	} {
		got := IndexOf(SliceValues(tt.input), tt.value)
		if got != tt.want {
			t.Errorf("IndexOf(%v, %d) = %d, want %d", tt.input, tt.value, got, tt.want)
		}
	}
}

func TestIndexOf_Infinite(t *testing.T) {
	var consumed int
	seq := func(yield func(int) bool) {
		for i := 0; ; i++ {
			consumed++
			if !yield(i) {
				return
			}
		}
	}
	if got := IndexOf(seq, 3); got != 3 {
		t.Errorf("got %d, want 3", got)
	}
	if consumed != 4 {
		t.Errorf("consumed %d elements, want 4", consumed)
	}
}

func TestIntersection(t *testing.T) {
	nan := math.NaN()
	for _, tt := range []struct {
		inputs [][]float64
		want   []float64
	}{
		{nil, nil},
		{[][]float64{nil}, nil},
		{[][]float64{{2, 1, 2, 3, 1}}, []float64{2, 1, 3}},
		{[][]float64{{2, 1}, {2, 3}}, []float64{2}},
		// The order is determined by the first input.
		{[][]float64{{3, 1, 2}, {1, 2, 3}}, []float64{3, 1, 2}},
		// Duplicates are removed.
		{[][]float64{{1, 2, 1, 2}, {2, 2, 1, 1}}, []float64{1, 2}},
		// Duplicates in one input don't make up for a lack in another.
		{[][]float64{{1, 2}, {1, 1, 2}, {2}}, []float64{2}},
		{[][]float64{{1, 2}, {2}, {1, 1, 2}}, []float64{2}},
		{[][]float64{{1, 2, 3, 4}, {4, 3, 2}, {3, 4, 5}}, []float64{3, 4}},
		{[][]float64{{1, 2}, {3, 4}}, nil},
		{[][]float64{{1, 2}, {}}, nil},
		{[][]float64{{}, {1, 2}}, nil},
		{[][]float64{{1, 2}, nil, {1, 2}}, nil},
		// NaN is not equal to itself.
		{[][]float64{{nan, 1}}, []float64{1}},
		{[][]float64{{nan, 1}, {nan, 1}}, []float64{1}},
	} {
		seqs := make([]iter.Seq[float64], len(tt.inputs))
		for i, s := range tt.inputs {
			seqs[i] = SliceValues(s)
		}
		seq := Intersection(seqs...)
		// The iterator must be reusable.
		for range 2 {
			got := slices.Collect(seq)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Intersection(%v) = %v, want %v", tt.inputs, got, tt.want)
			}
		}
	}
}

func TestIntersection_Break(t *testing.T) {
	for _, seqs := range [][]iter.Seq[int]{
		{Cycle(Range(3))},
		{Cycle(Range(3)), Range(3)},
	} {
		var got []int
		for v := range Intersection(seqs...) {
			got = append(got, v)
			if len(got) == 2 {
				break
			}
		}
		want := []int{0, 1}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}

func TestIntersection_Infinite(t *testing.T) {
	// The first iterator is infinite, but the iteration stops once all the common values are found.
	first := Cycle(SliceValues([]float64{0, 1, 2}))
	got := slices.Collect(Intersection(first, SliceValues([]float64{2, 1, math.NaN()})))
	want := []float64{1, 2}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// There are no common values, so the first iterator is not read.
	if got := slices.Collect(Intersection(first, SliceValues([]float64(nil)))); len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}
