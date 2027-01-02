package hi

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/shogo82148/hi/optional"
	"github.com/shogo82148/hi/tuple"
)

func TestWithout(t *testing.T) {
	type numbers []int
	original := numbers{2, 1, 3, 2, 4, 3}
	for _, tt := range []struct {
		values []int
		want   numbers
	}{
		{[]int{1, 2, 2}, numbers{3, 4, 3}},
		{[]int{1, 2, 3, 4}, numbers{}},
		{[]int{5}, original},
		{nil, original},
	} {
		input := slices.Clone(original)
		got := Without(input, tt.values...)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Without(%v, %v) = %v, want %v", input, tt.values, got, tt.want)
		}
		if len(got) > 0 {
			got[0] = -1
		}
		if !slices.Equal(input, original) {
			t.Errorf("Without(%v, %v) changed the input to %v", original, tt.values, input)
		}
	}
}

func TestDropWhile(t *testing.T) {
	for _, tt := range []struct {
		input []int
		want  []int
	}{
		{[]int{1, 4, 6, 4, 1}, []int{6, 4, 1}},
		{[]int{6, 4, 1}, []int{6, 4, 1}},
		{[]int{1, 4}, []int{}},
		{[]int{}, []int{}},
		{nil, nil},
	} {
		original := slices.Clone(tt.input)
		got := DropWhile(tt.input, func(_, v int) bool { return v < 5 })
		if !slices.Equal(got, tt.want) {
			t.Errorf("DropWhile(%v) = %v, want %v", tt.input, got, tt.want)
		}
		// The result is nil if and only if the input is nil.
		if (got == nil) != (tt.input == nil) {
			t.Errorf("DropWhile(%#v) = %#v, nilness must match the input", tt.input, got)
		}

		// The result must be independent of the input.
		for i := range got {
			got[i] = -1
		}
		if !slices.Equal(tt.input, original) {
			t.Errorf("DropWhile(%v) shares memory with the input", original)
		}
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		name     string
		input    []float64
		valid    bool
		expected float64
	}{
		{
			name:  "empty slice",
			input: []float64{},
			valid: false,
		},
		{
			name:     "single element slice",
			input:    []float64{1},
			valid:    true,
			expected: 1,
		},
		{
			name:     "multiple element slice",
			input:    []float64{1, 2, 3, 4, 5},
			valid:    true,
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Max(tt.input)
			if result.Valid() != tt.valid {
				t.Errorf("Max(%v) = %t, want %t", tt.input, result.Valid(), tt.valid)
			}
			if result.Valid() {
				v := result.Get()
				if v != tt.expected {
					t.Errorf("Max(%v) = %f, want %f", tt.input, v, tt.expected)
				}
			}
		})
	}
}

// Test for slices includes NaN.
func TestMax_Nan(t *testing.T) {
	input := []float64{
		0, 1, 2, math.NaN(), 4, 5,
	}
	result := Max(input)
	if !result.Valid() {
		t.Errorf("Max(%v) = %t, want %t", input, result.Valid(), true)
	}
	got := result.Get()
	if !math.IsNaN(got) {
		t.Errorf("Max(%v) = %f, want NaN", input, got)
	}
}

func TestSample(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}
	count := make([]int, 6)
	for range 100 {
		ret := Sample(input)
		if !ret.Valid() {
			t.Errorf("Sample(%v) = %t, want %t", input, ret.Valid(), true)
		}
		got := ret.Get()
		if got < 1 || got > 5 {
			t.Errorf("Sample(%v) = %d, want 1 <= x <= 5", input, got)
		}
		count[got]++
	}
	for i := 1; i <= 5; i++ {
		t.Logf("count[%d] = %d", i, count[i])
	}
}

func TestSampleN(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}
	count := make(map[tuple.Tuple3[int, int, int]]int)
	for range 10000 {
		ret := SampleN(input, 3)
		if len(ret) != 3 {
			t.Errorf("SampleN(%v, 3) = %d, want 3", input, len(ret))
		}
		count[tuple.New3(ret[0], ret[1], ret[2])]++
	}
	for k, v := range count {
		t.Logf("count[%v] = %d", k, v)
	}
}

func TestChain(t *testing.T) {
	for _, tt := range []struct {
		input [][]int
		want  []int
	}{
		{[][]int{{1, 2, 3}, {4, 5, 6}}, []int{1, 2, 3, 4, 5, 6}},
		{[][]int{{1}, nil, {}, {2, 3}}, []int{1, 2, 3}},
		{[][]int{{}, nil}, nil},
		{nil, nil},
	} {
		got := Chain(tt.input...)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Chain(%v) = %v, want %v", tt.input, got, tt.want)
		}
		if (got == nil) != (tt.want == nil) {
			t.Errorf("Chain(%v) = %#v, want %#v", tt.input, got, tt.want)
		}
	}
}

func TestChain_NotAliased(t *testing.T) {
	input := []int{1, 2, 3}
	got := Chain(input)
	got[0] = 42
	if input[0] != 1 {
		t.Errorf("modifying the result changed the input to %v", input)
	}
}

func TestDrop(t *testing.T) {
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
		original := slices.Clone(tt.input)
		got := Drop(tt.input, tt.n)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Drop(%v, %d) = %#v, want %v", tt.input, tt.n, got, tt.want)
		}
		// The result is nil if and only if the input is nil.
		if (got == nil) != (tt.input == nil) {
			t.Errorf("Drop(%#v, %d) = %#v, nilness must match the input", tt.input, tt.n, got)
		}

		// The result must be independent of the input.
		for i := range got {
			got[i] = -1
		}
		if !slices.Equal(tt.input, original) {
			t.Errorf("Drop(%v, %d) shares memory with the input", original, tt.n)
		}
	}
}

func TestDrop_Negative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("want panic, but not")
		}
	}()
	Drop([]int{1, 2, 3}, -1)
}

func TestDropRight(t *testing.T) {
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
		original := slices.Clone(tt.input)
		got := DropRight(tt.input, tt.n)
		if !slices.Equal(got, tt.want) {
			t.Errorf("DropRight(%v, %d) = %#v, want %v", tt.input, tt.n, got, tt.want)
		}
		// The result is nil if and only if the input is nil.
		if (got == nil) != (tt.input == nil) {
			t.Errorf("DropRight(%#v, %d) = %#v, nilness must match the input", tt.input, tt.n, got)
		}

		// The result must be independent of the input.
		for i := range got {
			got[i] = -1
		}
		if !slices.Equal(tt.input, original) {
			t.Errorf("DropRight(%v, %d) shares memory with the input", original, tt.n)
		}
	}
}

func TestDropRight_Negative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("want panic, but not")
		}
	}()
	DropRight([]int{1, 2, 3}, -1)
}

func TestDropRightWhile(t *testing.T) {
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
		original := slices.Clone(tt.input)
		got := DropRightWhile(tt.input, func(_, v int) bool { return v < 5 })
		if !slices.Equal(got, tt.want) {
			t.Errorf("DropRightWhile(%v) = %v, want %v", tt.input, got, tt.want)
		}
		// The result is nil if and only if the input is nil.
		if (got == nil) != (tt.input == nil) {
			t.Errorf("DropRightWhile(%#v) = %#v, nilness must match the input", tt.input, got)
		}

		// The result must be independent of the input.
		for i := range got {
			got[i] = -1
		}
		if !slices.Equal(tt.input, original) {
			t.Errorf("DropRightWhile(%v) shares memory with the input", original)
		}
	}
}

func TestDropRightWhile_Index(t *testing.T) {
	var indexes []int
	DropRightWhile([]int{1, 6, 4, 1}, func(i, v int) bool {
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
		got := slices.Clone(tt.input)
		Fill(got, 9, tt.start, tt.end)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Fill(%v, 9, %d, %d): got %v, want %v", tt.input, tt.start, tt.end, got, tt.want)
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
		got := FindIndex(tt.input, func(_, v int) bool { return v >= 5 })
		if got != tt.want {
			t.Errorf("FindIndex(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestFindIndex_Index(t *testing.T) {
	var indexes []int
	FindIndex([]int{1, 2, 5, 6}, func(i, v int) bool {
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
		got := FindLastIndex(tt.input, func(_, v int) bool { return v >= 5 })
		if got != tt.want {
			t.Errorf("FindLastIndex(%v) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestFindLastIndex_Index(t *testing.T) {
	var indexes []int
	FindLastIndex([]int{5, 6, 1, 2}, func(i, v int) bool {
		indexes = append(indexes, i)
		return v >= 5
	})
	if want := []int{3, 2, 1}; !slices.Equal(indexes, want) {
		t.Errorf("got %v, want %v", indexes, want)
	}
}

func TestFlatMap(t *testing.T) {
	for _, tt := range []struct {
		input []int
		want  []string
	}{
		{[]int{1, 2, 3}, []string{"b", "c", "c"}},
		{[]int{1}, nil},
		{[]int{}, nil},
		{nil, nil},
	} {
		// The mapper returns a nil slice for the index 0.
		got := FlatMap(tt.input, func(i, v int) []string {
			var ret []string
			for range i {
				ret = append(ret, string(rune('a'+v-1)))
			}
			return ret
		})
		if !slices.Equal(got, tt.want) {
			t.Errorf("FlatMap(%v) = %v, want %v", tt.input, got, tt.want)
		}
		if (got == nil) != (tt.want == nil) {
			t.Errorf("FlatMap(%v) = %#v, want %#v", tt.input, got, tt.want)
		}
	}
}

func TestFlatMap_ReuseBuffer(t *testing.T) {
	buf := make([]int, 2)
	got := FlatMap([]int{1, 2, 3}, func(_, v int) []int {
		buf[0], buf[1] = v, v*10
		return buf
	})
	if want := []int{1, 10, 2, 20, 3, 30}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFlatten(t *testing.T) {
	for _, tt := range []struct {
		input [][]int
		want  []int
	}{
		{[][]int{{1, 2, 3}, {4, 5, 6}}, []int{1, 2, 3, 4, 5, 6}},
		{[][]int{{1}, nil, {}, {2, 3}}, []int{1, 2, 3}},
		{[][]int{{}, nil}, nil},
		{nil, nil},
	} {
		got := Flatten(tt.input)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Flatten(%v) = %v, want %v", tt.input, got, tt.want)
		}
		if (got == nil) != (tt.want == nil) {
			t.Errorf("Flatten(%v) = %#v, want %#v", tt.input, got, tt.want)
		}
	}
}

func TestFlatten_OneLevel(t *testing.T) {
	got := Flatten([][][]int{{{1}, {2, 3}}, {{4}}})
	want := [][]int{{1}, {2, 3}, {4}}
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFromPairs(t *testing.T) {
	type pairs []tuple.Tuple2[string, int]
	for _, tt := range []struct {
		input pairs
		want  map[string]int
	}{
		{pairs{tuple.New2("a", 1), tuple.New2("b", 2)}, map[string]int{"a": 1, "b": 2}},
		// The last value wins for duplicate keys.
		{pairs{tuple.New2("a", 1), tuple.New2("b", 2), tuple.New2("a", 3)}, map[string]int{"a": 3, "b": 2}},
		{pairs{}, map[string]int{}},
		{nil, map[string]int{}},
	} {
		got := FromPairs(tt.input)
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
		{[]int{}, optional.None[int]()},
		{nil, optional.None[int]()},
	} {
		if got := Head(tt.input); got != tt.want {
			t.Errorf("Head(%v) = %v, want %v", tt.input, got, tt.want)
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
		got := IndexOf(tt.input, tt.value)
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
		original := slices.Clone(tt.input)
		got := Initial(tt.input)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Initial(%v) = %#v, want %v", tt.input, got, tt.want)
		}
		// The result is nil if and only if the input is nil.
		if (got == nil) != (tt.input == nil) {
			t.Errorf("Initial(%#v) = %#v, nilness must match the input", tt.input, got)
		}
		// The result must not share memory with the input.
		for i := range got {
			got[i] = -1
		}
		_ = append(got, -1)
		if !slices.Equal(tt.input, original) {
			t.Errorf("input is modified: got %v, want %v", tt.input, original)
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
		originals := make([][]float64, len(tt.inputs))
		for i, s := range tt.inputs {
			originals[i] = slices.Clone(s)
		}
		got := Intersection(tt.inputs...)
		if got == nil || !slices.Equal(got, tt.want) {
			t.Errorf("Intersection(%v) = %#v, want %v", tt.inputs, got, tt.want)
		}
		// The result must not share memory with the inputs.
		for i := range got {
			got[i] = -1
		}
		for i, s := range tt.inputs {
			if !slices.EqualFunc(s, originals[i], func(a, b float64) bool { return cmp.Compare(a, b) == 0 }) {
				t.Errorf("input %d is modified: got %v, want %v", i, s, originals[i])
			}
		}
	}
}
