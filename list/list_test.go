package list

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/shogo82148/hi/optional"
	"github.com/shogo82148/hi/tuple"
)

func checkListLen[T any](t *testing.T, l *List[T], len int) bool {
	if n := l.Len(); n != len {
		t.Errorf("l.Len() = %d, want %d", n, len)
		return false
	}
	return true
}

func checkListPointers[T any](t *testing.T, l *List[T], es []*Element[T]) {
	root := &l.root

	if !checkListLen(t, l, len(es)) {
		return
	}

	// zero length lists must be the zero value or properly initialized (sentinel circle)
	if len(es) == 0 {
		if l.root.next != nil && l.root.next != root || l.root.prev != nil && l.root.prev != root {
			t.Errorf("l.root.next = %p, l.root.prev = %p; both should both be nil or %p", l.root.next, l.root.prev, root)
		}
		return
	}
	// len(es) > 0

	// check internal and external prev/next connections
	for i, e := range es {
		prev := root
		Prev := (*Element[T])(nil)
		if i > 0 {
			prev = es[i-1]
			Prev = prev
		}
		if p := e.prev; p != prev {
			t.Errorf("elt[%d](%p).prev = %p, want %p", i, e, p, prev)
		}
		if p := e.Prev(); p != Prev {
			t.Errorf("elt[%d](%p).Prev() = %p, want %p", i, e, p, Prev)
		}

		next := root
		Next := (*Element[T])(nil)
		if i < len(es)-1 {
			next = es[i+1]
			Next = next
		}
		if n := e.next; n != next {
			t.Errorf("elt[%d](%p).next = %p, want %p", i, e, n, next)
		}
		if n := e.Next(); n != Next {
			t.Errorf("elt[%d](%p).Next() = %p, want %p", i, e, n, Next)
		}
	}
}

func TestList(t *testing.T) {
	l := New[string]()
	checkListPointers(t, l, []*Element[string]{})

	// Single element list
	e := l.PushFront("a")
	checkListPointers(t, l, []*Element[string]{e})
	l.MoveToFront(e)
	checkListPointers(t, l, []*Element[string]{e})
	l.MoveToBack(e)
	checkListPointers(t, l, []*Element[string]{e})
	l.Remove(e)
	checkListPointers(t, l, []*Element[string]{})

	// Bigger list
	e2 := l.PushFront("2")
	e1 := l.PushFront("1")
	e3 := l.PushBack("3")
	e4 := l.PushBack("banana")
	checkListPointers(t, l, []*Element[string]{e1, e2, e3, e4})

	l.Remove(e2)
	checkListPointers(t, l, []*Element[string]{e1, e3, e4})

	l.MoveToFront(e3) // move from middle
	checkListPointers(t, l, []*Element[string]{e3, e1, e4})

	l.MoveToFront(e1)
	l.MoveToBack(e3) // move from middle
	checkListPointers(t, l, []*Element[string]{e1, e4, e3})

	l.MoveToFront(e3) // move from back
	checkListPointers(t, l, []*Element[string]{e3, e1, e4})
	l.MoveToFront(e3) // should be no-op
	checkListPointers(t, l, []*Element[string]{e3, e1, e4})

	l.MoveToBack(e3) // move from front
	checkListPointers(t, l, []*Element[string]{e1, e4, e3})
	l.MoveToBack(e3) // should be no-op
	checkListPointers(t, l, []*Element[string]{e1, e4, e3})

	e2 = l.InsertBefore("2", e1) // insert before front
	checkListPointers(t, l, []*Element[string]{e2, e1, e4, e3})
	l.Remove(e2)
	e2 = l.InsertBefore("2", e4) // insert before middle
	checkListPointers(t, l, []*Element[string]{e1, e2, e4, e3})
	l.Remove(e2)
	e2 = l.InsertBefore("2", e3) // insert before back
	checkListPointers(t, l, []*Element[string]{e1, e4, e2, e3})
	l.Remove(e2)

	e2 = l.InsertAfter("2", e1) // insert after front
	checkListPointers(t, l, []*Element[string]{e1, e2, e4, e3})
	l.Remove(e2)
	e2 = l.InsertAfter("2", e4) // insert after middle
	checkListPointers(t, l, []*Element[string]{e1, e4, e2, e3})
	l.Remove(e2)
	e2 = l.InsertAfter("2", e3) // insert after back
	checkListPointers(t, l, []*Element[string]{e1, e4, e3, e2})
	l.Remove(e2)

	// Check standard iteration.
	str := ""
	for e := l.Front(); e != nil; e = e.Next() {
		str += e.Value + ","
	}
	if str != "1,banana,3," {
		t.Errorf("l = %s, want 1,banana,3,", str)
	}

	// Clear all elements by iterating
	var next *Element[string]
	for e := l.Front(); e != nil; e = next {
		next = e.Next()
		l.Remove(e)
	}
	checkListPointers(t, l, []*Element[string]{})
}

func TestWithout(t *testing.T) {
	collect := func(l *List[int]) []int {
		var ret []int
		for _, v := range l.Forward() {
			ret = append(ret, v)
		}
		return ret
	}

	original := []int{2, 1, 3, 2, 4, 3}
	for _, tt := range []struct {
		input  []int
		values []int
		want   []int
	}{
		{original, []int{1, 2, 2}, []int{3, 4, 3}},
		{original, []int{1, 2, 3, 4}, nil},
		{original, []int{5}, original},
		{original, nil, original},
		{nil, []int{1}, nil},
	} {
		var l List[int]
		for _, v := range tt.input {
			l.PushBack(v)
		}

		ret := Without(&l, tt.values...)
		if got := collect(ret); !slices.Equal(got, tt.want) {
			t.Errorf("Without(%v, %v) = %v, want %v", tt.input, tt.values, got, tt.want)
		}
		checkListLen(t, ret, len(tt.want))

		// The result must be independent of the input.
		ret.PushBack(-1)
		if got := collect(&l); !slices.Equal(got, tt.input) {
			t.Errorf("Without(%v, %v) changed the input to %v", tt.input, tt.values, got)
		}
	}
}

func TestChain(t *testing.T) {
	collect := func(l *List[int]) []int {
		var ret []int
		for _, v := range l.Forward() {
			ret = append(ret, v)
		}
		return ret
	}

	for _, tt := range []struct {
		input [][]int
		want  []int
	}{
		{[][]int{{1, 2, 3}, {4, 5, 6}}, []int{1, 2, 3, 4, 5, 6}},
		{[][]int{{1}, nil, {2, 3}}, []int{1, 2, 3}},
		{[][]int{nil, nil}, nil},
		{nil, nil},
	} {
		var lists []*List[int]
		for _, values := range tt.input {
			var l List[int]
			for _, v := range values {
				l.PushBack(v)
			}
			lists = append(lists, &l)
		}
		got := Chain(lists...)
		if !slices.Equal(collect(got), tt.want) {
			t.Errorf("Chain(%v) = %v, want %v", tt.input, collect(got), tt.want)
		}
		if got.Len() != len(tt.want) {
			t.Errorf("Chain(%v).Len() = %d, want %d", tt.input, got.Len(), len(tt.want))
		}

		// The inputs must not be modified, even if the result is.
		got.PushBack(42)
		for i, l := range lists {
			if !slices.Equal(collect(l), tt.input[i]) {
				t.Errorf("Chain changed lists[%d] to %v, want %v", i, collect(l), tt.input[i])
			}
		}
	}
}

func TestChain_SameList(t *testing.T) {
	var l List[int]
	l.PushBack(1)
	l.PushBack(2)
	var got []int
	for _, v := range Chain(&l, &l).Forward() {
		got = append(got, v)
	}
	if want := []int{1, 2, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("Chain(l, l) = %v, want %v", got, want)
	}
}

func TestDrop(t *testing.T) {
	collect := func(l *List[int]) []int {
		var ret []int
		for _, v := range l.Forward() {
			ret = append(ret, v)
		}
		return ret
	}

	input := []int{1, 2, 3}
	for _, tt := range []struct {
		input []int
		n     int
		want  []int
	}{
		{input, 0, input},
		{input, 1, []int{2, 3}},
		{input, 3, nil},
		{input, 4, nil},
		{nil, 0, nil},
		{nil, 1, nil},
	} {
		var l List[int]
		for _, v := range tt.input {
			l.PushBack(v)
		}

		ret := Drop(&l, tt.n)
		if got := collect(ret); !slices.Equal(got, tt.want) {
			t.Errorf("Drop(%v, %d) = %v, want %v", tt.input, tt.n, got, tt.want)
		}
		checkListLen(t, ret, len(tt.want))

		// The result must be independent of the input.
		ret.PushBack(-1)
		if got := collect(&l); !slices.Equal(got, tt.input) {
			t.Errorf("Drop(%v, %d) changed the input to %v", tt.input, tt.n, got)
		}
	}
}

func TestDrop_Negative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("want panic, but not")
		}
	}()
	Drop(New[int](), -1)
}

func TestDropRight(t *testing.T) {
	collect := func(l *List[int]) []int {
		var ret []int
		for _, v := range l.Forward() {
			ret = append(ret, v)
		}
		return ret
	}

	input := []int{1, 2, 3}
	for _, tt := range []struct {
		input []int
		n     int
		want  []int
	}{
		{input, 0, input},
		{input, 1, []int{1, 2}},
		{input, 2, []int{1}},
		{input, 3, nil},
		{input, 4, nil},
		{input, math.MaxInt, nil},
		{nil, 0, nil},
		{nil, 1, nil},
	} {
		var l List[int]
		for _, v := range tt.input {
			l.PushBack(v)
		}

		ret := DropRight(&l, tt.n)
		if got := collect(ret); !slices.Equal(got, tt.want) {
			t.Errorf("DropRight(%v, %d) = %v, want %v", tt.input, tt.n, got, tt.want)
		}
		checkListLen(t, ret, len(tt.want))

		// The result must be independent of the input.
		ret.PushBack(-1)
		if got := collect(&l); !slices.Equal(got, tt.input) {
			t.Errorf("DropRight(%v, %d) changed the input to %v", tt.input, tt.n, got)
		}
	}
}

func TestDropRight_Negative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("want panic, but not")
		}
	}()
	DropRight(New[int](), -1)
}

func TestDropRightWhile(t *testing.T) {
	collect := func(l *List[int]) []int {
		var ret []int
		for _, v := range l.Forward() {
			ret = append(ret, v)
		}
		return ret
	}

	for _, tt := range []struct {
		input []int
		want  []int
	}{
		{[]int{1, 4, 6, 4, 1}, []int{1, 4, 6}},
		{[]int{6, 1, 7, 2, 3, 8, 4}, []int{6, 1, 7, 2, 3, 8}},
		{[]int{1, 4, 6}, []int{1, 4, 6}},
		{[]int{1, 4}, []int{}},
		{[]int{}, []int{}},
		{nil, nil},
	} {
		var l List[int]
		for _, v := range tt.input {
			l.PushBack(v)
		}

		ret := DropRightWhile(&l, func(_, v int) bool { return v < 5 })
		if got := collect(ret); !slices.Equal(got, tt.want) {
			t.Errorf("DropRightWhile(%v) = %v, want %v", tt.input, got, tt.want)
		}
		checkListLen(t, ret, len(tt.want))

		// The result must be independent of the input.
		ret.PushBack(-1)
		if got := collect(&l); !slices.Equal(got, tt.input) {
			t.Errorf("DropRightWhile(%v) changed the input to %v", tt.input, got)
		}
	}
}

func TestDropRightWhile_Index(t *testing.T) {
	var l List[int]
	for _, v := range []int{1, 6, 4, 1} {
		l.PushBack(v)
	}
	var indexes []int
	DropRightWhile(&l, func(i, v int) bool {
		indexes = append(indexes, i)
		return v < 5
	})
	if want := []int{3, 2, 1}; !slices.Equal(indexes, want) {
		t.Errorf("got %v, want %v", indexes, want)
	}
}

func TestFill(t *testing.T) {
	for _, tt := range []struct {
		input      []int
		start, end int
		want       []int
	}{
		{[]int{1, 2, 3, 4}, 0, 4, []int{9, 9, 9, 9}},
		{[]int{1, 2, 3, 4}, 1, 3, []int{1, 9, 9, 4}},
		{[]int{1, 2, 3, 4}, -3, -1, []int{1, 9, 9, 4}},
		{[]int{1, 2, 3, 4}, -1, 4, []int{1, 2, 3, 9}},
		{[]int{1, 2, 3, 4}, 2, math.MaxInt, []int{1, 2, 9, 9}},
		{[]int{1, 2, 3, 4}, math.MinInt, 2, []int{9, 9, 3, 4}},
		{[]int{1, 2, 3, 4}, 2, 2, []int{1, 2, 3, 4}},
		{[]int{1, 2, 3, 4}, 3, 1, []int{1, 2, 3, 4}},
		{[]int{1, 2, 3, 4}, 4, 5, []int{1, 2, 3, 4}},
		{[]int{1, 2, 3, 4}, -6, -5, []int{1, 2, 3, 4}},
		{[]int{}, 0, 1, []int{}},
		{nil, -1, 1, nil},
	} {
		var l List[int]
		var es []*Element[int]
		for _, v := range tt.input {
			es = append(es, l.PushBack(v))
		}

		Fill(&l, 9, tt.start, tt.end)
		var got []int
		for _, v := range l.Forward() {
			got = append(got, v)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("Fill(%v, 9, %d, %d): got %v, want %v", tt.input, tt.start, tt.end, got, tt.want)
		}
		// The elements themselves must be kept.
		checkListPointers(t, &l, es)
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
		var l List[int]
		for _, v := range tt.input {
			l.PushBack(v)
		}
		got := FindIndex(&l, func(_, v int) bool { return v >= 5 })
		if got != tt.want {
			t.Errorf("FindIndex(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestFindIndex_Index(t *testing.T) {
	var l List[int]
	for _, v := range []int{1, 2, 5, 6} {
		l.PushBack(v)
	}
	var indexes []int
	FindIndex(&l, func(i, v int) bool {
		indexes = append(indexes, i)
		return v >= 5
	})
	if want := []int{0, 1, 2}; !slices.Equal(indexes, want) {
		t.Errorf("got %v, want %v", indexes, want)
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
		var l List[int]
		for _, v := range tt.input {
			l.PushBack(v)
		}
		got := FindLastIndex(&l, func(_, v int) bool { return v >= 5 })
		if got != tt.want {
			t.Errorf("FindLastIndex(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestFindLastIndex_Index(t *testing.T) {
	var l List[int]
	for _, v := range []int{5, 6, 1, 2} {
		l.PushBack(v)
	}
	var indexes []int
	FindLastIndex(&l, func(i, v int) bool {
		indexes = append(indexes, i)
		return v >= 5
	})
	if want := []int{3, 2, 1}; !slices.Equal(indexes, want) {
		t.Errorf("got %v, want %v", indexes, want)
	}
}

func TestFlatMap(t *testing.T) {
	l := New[int]()
	for i := range 4 {
		l.PushBack(i * 10)
	}

	// The mapper returns an empty list for the index 0.
	mapped := FlatMap(l, func(index int, value int) *List[string] {
		ret := New[string]()
		for range index {
			ret.PushBack(fmt.Sprintf("%d:%d", index, value))
		}
		return ret
	})

	got := make([]string, 0, mapped.Len())
	for _, v := range mapped.Forward() {
		got = append(got, v)
	}
	want := []string{"1:10", "2:20", "2:20", "3:30", "3:30", "3:30"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if mapped.Len() != len(want) {
		t.Errorf("got length %d, want %d", mapped.Len(), len(want))
	}
}

func TestFlatMap_Empty(t *testing.T) {
	var l List[int]
	got := FlatMap(&l, func(_ int, _ int) *List[int] {
		t.Error("the mapper must not be called")
		return New[int]()
	})
	if got.Len() != 0 {
		t.Errorf("got length %d, want 0", got.Len())
	}
}

func TestFlatten(t *testing.T) {
	collect := func(l *List[int]) []int {
		var ret []int
		for _, v := range l.Forward() {
			ret = append(ret, v)
		}
		return ret
	}

	for _, tt := range []struct {
		input [][]int
		want  []int
	}{
		{[][]int{{1, 2, 3}, {4, 5, 6}}, []int{1, 2, 3, 4, 5, 6}},
		{[][]int{{1}, nil, {2, 3}}, []int{1, 2, 3}},
		{[][]int{nil, nil}, nil},
		{nil, nil},
	} {
		var nested List[*List[int]]
		for _, values := range tt.input {
			l := New[int]()
			for _, v := range values {
				l.PushBack(v)
			}
			nested.PushBack(l)
		}
		got := Flatten(&nested)
		if !slices.Equal(collect(got), tt.want) {
			t.Errorf("Flatten(%v) = %v, want %v", tt.input, collect(got), tt.want)
		}
		if got.Len() != len(tt.want) {
			t.Errorf("Flatten(%v).Len() = %d, want %d", tt.input, got.Len(), len(tt.want))
		}

		// The inputs must not be modified, even if the result is.
		got.PushBack(42)
		if nested.Len() != len(tt.input) {
			t.Errorf("Flatten changed the length of the list to %d, want %d", nested.Len(), len(tt.input))
		}
		i := 0
		for _, l := range nested.Forward() {
			if !slices.Equal(collect(l), tt.input[i]) {
				t.Errorf("Flatten changed the list %d to %v, want %v", i, collect(l), tt.input[i])
			}
			i++
		}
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
		var l List[tuple.Tuple2[string, int]]
		for _, v := range tt.input {
			l.PushBack(v)
		}
		got := FromPairs(&l)
		if got == nil {
			t.Errorf("FromPairs(%v) = nil, want a non-nil map", tt.input)
		}
		if !maps.Equal(got, tt.want) {
			t.Errorf("FromPairs(%v) = %v, want %v", tt.input, got, tt.want)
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
		{nil, optional.None[int]()},
	} {
		var l List[int]
		for _, v := range tt.input {
			l.PushBack(v)
		}
		if got := Head(&l); got != tt.want {
			t.Errorf("Head(%v) = %v, want %v", tt.input, got, tt.want)
		}
		if l.Len() != len(tt.input) {
			t.Errorf("Head(%v) changed the length of the list to %d", tt.input, l.Len())
		}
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
		var l List[int]
		for _, v := range tt.input {
			l.PushBack(v)
		}
		got := IndexOf(&l, tt.value)
		if got != tt.want {
			t.Errorf("IndexOf(%v, %d) = %d, want %d", tt.input, tt.value, got, tt.want)
		}
	}
}

func TestInitial(t *testing.T) {
	for _, tt := range []struct {
		input []int
		want  []int
	}{
		{[]int{1, 2, 3}, []int{1, 2}},
		{[]int{1, 2}, []int{1}},
		{[]int{1}, nil},
		{[]int{}, nil},
		{nil, nil},
	} {
		var l List[int]
		for _, v := range tt.input {
			l.PushBack(v)
		}
		var got []int
		for _, v := range Initial(&l).Forward() {
			got = append(got, v)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("Initial(%v) = %v, want %v", tt.input, got, tt.want)
		}
		// The input must not be modified.
		if l.Len() != len(tt.input) {
			t.Errorf("input is modified: got length %d, want %d", l.Len(), len(tt.input))
		}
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
		lists := make([]*List[float64], len(tt.inputs))
		for i, s := range tt.inputs {
			lists[i] = New[float64]()
			for _, v := range s {
				lists[i].PushBack(v)
			}
		}
		var got []float64
		for _, v := range Intersection(lists...).Forward() {
			got = append(got, v)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("Intersection(%v) = %v, want %v", tt.inputs, got, tt.want)
		}
		// The inputs must not be modified.
		for i, l := range lists {
			if l.Len() != len(tt.inputs[i]) {
				t.Errorf("input %d is modified: got length %d, want %d", i, l.Len(), len(tt.inputs[i]))
			}
		}
	}
}
