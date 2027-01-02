package it

import (
	"iter"
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestCycle(t *testing.T) {
	got := make([]int, 0, 10)
	seq := SliceValues([]int{1, 2, 3, 4})
	for v := range Cycle(seq) {
		got = append(got, v)
		if len(got) >= 10 {
			break
		}
	}
	want := []int{1, 2, 3, 4, 1, 2, 3, 4, 1, 2}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRepeat(t *testing.T) {
	seq := Repeat(123)

	got := make([]int, 0, 5)
	for v := range seq {
		got = append(got, v)
		if len(got) >= 5 {
			break
		}
	}
	want := []int{123, 123, 123, 123, 123}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRepeatN(t *testing.T) {
	seq := RepeatN(123, 5)

	got := Append(make([]int, 0, 5), seq)
	want := []int{123, 123, 123, 123, 123}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAccumulate(t *testing.T) {
	seq := SliceValues([]int{1, 2, 3, 4})
	got := make([]int, 0, 4)
	add := func(a, b int) int { return a + b }
	for v := range Accumulate(seq, add) {
		got = append(got, v)
	}
	want := []int{1, 3, 6, 10}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestChain(t *testing.T) {
	seq := Chain(
		SliceValues([]int{1, 2, 3, 4}),
		SliceValues([]int{5, 6, 7, 8}),
	)
	got := Append(make([]int, 0, 8), seq)
	want := []int{1, 2, 3, 4, 5, 6, 7, 8}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestChainFromIterables(t *testing.T) {
	seq := ChainFromIterables(SliceValues([]iter.Seq[int]{
		SliceValues([]int{1, 2, 3, 4}),
		SliceValues([]int{5, 6, 7, 8}),
	}))
	got := Append(make([]int, 0, 8), seq)
	want := []int{1, 2, 3, 4, 5, 6, 7, 8}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCompress(t *testing.T) {
	seq := Compress(
		SliceValues([]int{1, 2, 3, 4}),
		SliceValues([]bool{true, false, true, false}),
	)
	got := Append(make([]int, 0, 2), seq)
	want := []int{1, 3}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFilterFalse(t *testing.T) {
	seq := FilterFalse(
		Range(10),
		func(v int) bool { return v%2 != 0 },
	)
	got := Append(make([]int, 0, 5), seq)
	want := []int{0, 2, 4, 6, 8}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestTee(t *testing.T) {
	s := Tee(Range(3), 2)
	if len(s) != 2 {
		t.Fatalf("got %d, want %d", len(s), 2)
	}

	next0, stop0 := iter.Pull(s[0])
	defer stop0()
	next1, stop1 := iter.Pull(s[1])
	defer stop1()

	i := 0
	for {
		v0, ok0 := next0()
		v1, ok1 := next1()
		if !ok0 || !ok1 {
			break
		}
		if v0 != v1 {
			t.Errorf("got %d, want %d", v0, v1)
		}
		i++
	}
	if i != 3 {
		t.Errorf("got %d, want %d", i, 3)
	}
}

func TestTee2(t *testing.T) {
	s := Tee2(SliceIter([]string{"zero", "one", "two"}), 2)
	if len(s) != 2 {
		t.Fatalf("got %d, want %d", len(s), 2)
	}

	next0, stop0 := iter.Pull2(s[0])
	defer stop0()
	next1, stop1 := iter.Pull2(s[1])
	defer stop1()

	i := 0
	for {
		k0, v0, ok0 := next0()
		k1, v1, ok1 := next1()
		if !ok0 || !ok1 {
			break
		}
		if k0 != k1 || v0 != v1 {
			t.Errorf("got (%d, %s), want (%d, %s)", k0, v0, k1, v1)
		}
		i++
	}
	if i != 3 {
		t.Errorf("got %d, want %d", i, 3)
	}
}

func BenchmarkTee(b *testing.B) {
	s := Tee(Range(b.N), 2)
	next0, stop0 := iter.Pull(s[0])
	defer stop0()
	next1, stop1 := iter.Pull(s[1])
	defer stop1()

	i := 0
	for {
		v0, ok0 := next0()
		v1, ok1 := next1()
		if !ok0 || !ok1 {
			break
		}
		if v0 != v1 {
			b.Errorf("got %d, want %d", v0, v1)
		}
		i++
	}
	if i != b.N {
		b.Errorf("got %d, want %d", i, b.N)
	}
}

func BenchmarkTee2(b *testing.B) {
	s := Tee2(Enumerate(Range(b.N)), 2)
	next0, stop0 := iter.Pull2(s[0])
	defer stop0()
	next1, stop1 := iter.Pull2(s[1])
	defer stop1()

	i := 0
	for {
		k0, v0, ok0 := next0()
		k1, v1, ok1 := next1()
		if !ok0 || !ok1 {
			break
		}
		if k0 != k1 || v0 != v1 {
			b.Errorf("got (%d, %d), want (%d, %d)", k0, v0, k1, v1)
		}
		i++
	}
	if i != b.N {
		b.Errorf("got %d, want %d", i, b.N)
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
		seq := Drop(SliceValues(tt.input), tt.n)
		// The iterator must be reusable.
		for range 2 {
			got := slices.Collect(seq)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Drop(%v, %d) = %v, want %v", tt.input, tt.n, got, tt.want)
			}
		}
	}
}

func TestDrop_Break(t *testing.T) {
	var got []int
	// Cycle is infinite, so this also checks that Drop is lazy.
	for v := range Drop(Cycle(Range(3)), 4) {
		got = append(got, v)
		if len(got) == 3 {
			break
		}
	}
	want := []int{1, 2, 0}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDrop_Negative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("want panic, but not")
		}
	}()
	Drop(Range(3), -1)
}

func TestDrop2(t *testing.T) {
	input := []string{"zero", "one", "two"}
	for _, tt := range []struct {
		input      []string
		n          int
		wantKeys   []int
		wantValues []string
	}{
		{input, 0, []int{0, 1, 2}, input},
		{input, 1, []int{1, 2}, []string{"one", "two"}},
		{input, 3, nil, nil},
		{input, 4, nil, nil},
		{nil, 0, nil, nil},
		{nil, 1, nil, nil},
	} {
		seq := Drop2(SliceIter(tt.input), tt.n)
		// The iterator must be reusable.
		for range 2 {
			var keys []int
			var values []string
			for k, v := range seq {
				keys = append(keys, k)
				values = append(values, v)
			}
			if !slices.Equal(keys, tt.wantKeys) || !slices.Equal(values, tt.wantValues) {
				t.Errorf("Drop2(%v, %d) = %v, %v, want %v, %v", tt.input, tt.n, keys, values, tt.wantKeys, tt.wantValues)
			}
		}
	}
}

func TestDrop2_Break(t *testing.T) {
	var got []int
	// Cycle2 is infinite, so this also checks that Drop2 is lazy.
	for k := range Drop2(Cycle2(SliceIter([]string{"zero", "one", "two"})), 4) {
		got = append(got, k)
		if len(got) == 3 {
			break
		}
	}
	want := []int{1, 2, 0}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDrop2_Negative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("want panic, but not")
		}
	}()
	Drop2(SliceIter([]int{1, 2, 3}), -1)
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
		seq := DropRight(SliceValues(tt.input), tt.n)
		// The iterator must be reusable.
		for range 2 {
			got := slices.Collect(seq)
			if !slices.Equal(got, tt.want) {
				t.Errorf("DropRight(%v, %d) = %v, want %v", tt.input, tt.n, got, tt.want)
			}
		}
	}
}

func TestDropRight_Break(t *testing.T) {
	var got []int
	// Cycle is infinite, so this also checks that DropRight is lazy.
	for v := range DropRight(Cycle(Range(3)), 4) {
		got = append(got, v)
		if len(got) == 5 {
			break
		}
	}
	want := []int{0, 1, 2, 0, 1}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDropRight_Negative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("want panic, but not")
		}
	}()
	DropRight(Range(3), -1)
}

func TestDropRight2(t *testing.T) {
	input := []string{"zero", "one", "two"}
	for _, tt := range []struct {
		input      []string
		n          int
		wantKeys   []int
		wantValues []string
	}{
		{input, 0, []int{0, 1, 2}, input},
		{input, 1, []int{0, 1}, []string{"zero", "one"}},
		{input, 2, []int{0}, []string{"zero"}},
		{input, 3, nil, nil},
		{input, 4, nil, nil},
		{input, math.MaxInt, nil, nil},
		{nil, 0, nil, nil},
		{nil, 1, nil, nil},
	} {
		seq := DropRight2(SliceIter(tt.input), tt.n)
		// The iterator must be reusable.
		for range 2 {
			var keys []int
			var values []string
			for k, v := range seq {
				keys = append(keys, k)
				values = append(values, v)
			}
			if !slices.Equal(keys, tt.wantKeys) || !slices.Equal(values, tt.wantValues) {
				t.Errorf("DropRight2(%v, %d) = %v, %v, want %v, %v", tt.input, tt.n, keys, values, tt.wantKeys, tt.wantValues)
			}
		}
	}
}

func TestDropRight2_Break(t *testing.T) {
	var got []int
	// Cycle2 is infinite, so this also checks that DropRight2 is lazy.
	for k := range DropRight2(Cycle2(SliceIter([]string{"zero", "one", "two"})), 4) {
		got = append(got, k)
		if len(got) == 5 {
			break
		}
	}
	want := []int{0, 1, 2, 0, 1}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDropRight2_Negative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("want panic, but not")
		}
	}()
	DropRight2(SliceIter([]int{1, 2, 3}), -1)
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
		seq := DropRightWhile(SliceValues(tt.input), func(v int) bool { return v < 5 })
		// The iterator must be reusable.
		for range 2 {
			got := slices.Collect(seq)
			if !slices.Equal(got, tt.want) {
				t.Errorf("DropRightWhile(%v) = %v, want %v", tt.input, got, tt.want)
			}
		}
	}
}

func TestDropRightWhile_Break(t *testing.T) {
	// Cycle is infinite, so this also checks that DropRightWhile is lazy.
	seq := DropRightWhile(Cycle(Range(3)), func(v int) bool { return v < 2 })
	want := []int{0, 1, 2, 0, 1, 2}
	// Break both on buffered elements and on elements that do not satisfy the predicate.
	for n := 1; n <= len(want); n++ {
		var got []int
		for v := range seq {
			got = append(got, v)
			if len(got) == n {
				break
			}
		}
		if !slices.Equal(got, want[:n]) {
			t.Errorf("got %v, want %v", got, want[:n])
		}
	}
}

func TestDropRightWhile2(t *testing.T) {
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
		seq := DropRightWhile2(SliceIter(tt.input), func(_, v int) bool { return v < 5 })
		// The iterator must be reusable.
		for range 2 {
			var got []int
			for k, v := range seq {
				if k != len(got) {
					t.Errorf("DropRightWhile2(%v): got key %d, want %d", tt.input, k, len(got))
				}
				got = append(got, v)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("DropRightWhile2(%v) = %v, want %v", tt.input, got, tt.want)
			}
		}
	}
}

func TestDropRightWhile2_Break(t *testing.T) {
	// Cycle2 is infinite, so this also checks that DropRightWhile2 is lazy.
	seq := DropRightWhile2(
		Cycle2(SliceIter([]string{"zero", "one", "two"})),
		func(k int, _ string) bool { return k < 2 },
	)
	want := []int{0, 1, 2, 0, 1, 2}
	// Break both on buffered pairs and on pairs that do not satisfy the predicate.
	for n := 1; n <= len(want); n++ {
		var got []int
		for k := range seq {
			got = append(got, k)
			if len(got) == n {
				break
			}
		}
		if !slices.Equal(got, want[:n]) {
			t.Errorf("got %v, want %v", got, want[:n])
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
		seq := Initial(SliceValues(tt.input))
		// The iterator must be reusable.
		for range 2 {
			got := slices.Collect(seq)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Initial(%v) = %v, want %v", tt.input, got, tt.want)
			}
		}
	}
}

func TestInitial_Break(t *testing.T) {
	var got []int
	// Cycle is infinite, so this also checks that Initial is lazy.
	for v := range Initial(Cycle(Range(3))) {
		got = append(got, v)
		if len(got) == 5 {
			break
		}
	}
	want := []int{0, 1, 2, 0, 1}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInitial2(t *testing.T) {
	for _, tt := range []struct {
		input      []string
		wantKeys   []int
		wantValues []string
	}{
		{[]string{"zero", "one", "two"}, []int{0, 1}, []string{"zero", "one"}},
		{[]string{"zero", "one"}, []int{0}, []string{"zero"}},
		{[]string{"zero"}, nil, nil},
		{[]string{}, nil, nil},
		{nil, nil, nil},
	} {
		seq := Initial2(SliceIter(tt.input))
		// The iterator must be reusable.
		for range 2 {
			var keys []int
			var values []string
			for k, v := range seq {
				keys = append(keys, k)
				values = append(values, v)
			}
			if !slices.Equal(keys, tt.wantKeys) {
				t.Errorf("Initial2(%v) keys = %v, want %v", tt.input, keys, tt.wantKeys)
			}
			if !slices.Equal(values, tt.wantValues) {
				t.Errorf("Initial2(%v) values = %v, want %v", tt.input, values, tt.wantValues)
			}
		}
	}
}

func TestInitial2_Break(t *testing.T) {
	var got []int
	// Cycle2 is infinite, so this also checks that Initial2 is lazy.
	for k := range Initial2(Cycle2(SliceIter([]string{"zero", "one", "two"}))) {
		got = append(got, k)
		if len(got) == 5 {
			break
		}
	}
	want := []int{0, 1, 2, 0, 1}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
