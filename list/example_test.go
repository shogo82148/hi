package list_test

import (
	"fmt"

	"github.com/shogo82148/hi/list"
	"github.com/shogo82148/hi/tuple"
)

func ExampleZip2() {
	var l1 list.List[int]
	var l2 list.List[string]
	l1.PushBack(1)
	l1.PushBack(2)
	l1.PushBack(3)
	l2.PushBack("one")
	l2.PushBack("two")
	l2.PushBack("three")

	l := list.Zip2(&l1, &l2)
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// (1, one)
	// (2, two)
	// (3, three)
}

func ExampleUnzip2() {
	var l list.List[tuple.Tuple2[int, string]]
	l.PushBack(tuple.New2(1, "one"))
	l.PushBack(tuple.New2(2, "two"))
	l.PushBack(tuple.New2(3, "three"))

	l1, l2 := list.Unzip2(&l)
	for e := l1.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	for e := l2.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 1
	// 2
	// 3
	// one
	// two
	// three
}

func ExampleFilter() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	l.PushBack(4)
	l.PushBack(5)

	m := list.Filter(&l, func(_, v int) bool { return v > 3 })
	for e := m.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 4
	// 5
}

func ExampleWithout() {
	var l list.List[string]
	l.PushBack("red")
	l.PushBack("blue")
	l.PushBack("red")
	l.PushBack("green")
	l.PushBack("blue")

	m := list.Without(&l, "red", "green")
	for e := m.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// blue
	// blue
}

func ExampleChain() {
	var l1, l2 list.List[int]
	l1.PushBack(1)
	l1.PushBack(2)
	l2.PushBack(3)
	l2.PushBack(4)

	m := list.Chain(&l1, &l2)
	for e := m.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 1
	// 2
	// 3
	// 4
}

func ExampleDrop() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	l.PushBack(4)

	m := list.Drop(&l, 2)
	for e := m.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 3
	// 4
}

func ExampleDropRight() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	l.PushBack(4)

	m := list.DropRight(&l, 2)
	for e := m.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 1
	// 2
}

func ExampleDropRightWhile() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(6)
	l.PushBack(4)
	l.PushBack(1)

	m := list.DropRightWhile(&l, func(_, v int) bool { return v < 5 })
	for e := m.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 1
	// 6
}

func ExampleFill() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	l.PushBack(4)

	list.Fill(&l, 0, 1, 3)
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 1
	// 0
	// 0
	// 4
}

func ExampleFindIndex() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(4)
	l.PushBack(6)

	fmt.Println(list.FindIndex(&l, func(_, v int) bool { return v > 3 }))
	fmt.Println(list.FindIndex(&l, func(_, v int) bool { return v > 6 }))
	// Output:
	// 1
	// -1
}

func ExampleFindLastIndex() {
	var l list.List[int]
	l.PushBack(4)
	l.PushBack(6)
	l.PushBack(1)

	fmt.Println(list.FindLastIndex(&l, func(_, v int) bool { return v > 3 }))
	fmt.Println(list.FindLastIndex(&l, func(_, v int) bool { return v > 6 }))
	// Output:
	// 1
	// -1
}

func ExampleFlatMap() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)

	m := list.FlatMap(&l, func(_, v int) *list.List[int] {
		ret := list.New[int]()
		ret.PushBack(v)
		ret.PushBack(v * 10)
		return ret
	})
	for e := m.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 1
	// 10
	// 2
	// 20
}

func ExampleFlatten() {
	l1 := list.New[int]()
	l1.PushBack(1)
	l1.PushBack(2)
	l2 := list.New[int]()
	l2.PushBack(3)

	var nested list.List[*list.List[int]]
	nested.PushBack(l1)
	nested.PushBack(l2)

	m := list.Flatten(&nested)
	for e := m.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 1
	// 2
	// 3
}

func ExampleFromPairs() {
	var l list.List[tuple.Tuple2[string, int]]
	l.PushBack(tuple.New2("one", 1))
	l.PushBack(tuple.New2("two", 2))
	fmt.Println(list.FromPairs(&l))
	// Output:
	// map[one:1 two:2]
}

func ExampleHead() {
	var l list.List[int]
	fmt.Println(list.Head(&l).Valid())

	l.PushBack(1)
	l.PushBack(2)
	fmt.Println(list.Head(&l).Get())
	// Output:
	// false
	// 1
}

func ExampleIndexOf() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(1)
	l.PushBack(2)
	fmt.Println(list.IndexOf(&l, 2))
	fmt.Println(list.IndexOf(&l, 3))
	// Output:
	// 1
	// -1
}

func ExampleInitial() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)

	m := list.Initial(&l)
	for e := m.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 1
	// 2
}

func ExampleIntersection() {
	var a, b list.List[int]
	for _, v := range []int{3, 2, 1, 2} {
		a.PushBack(v)
	}
	for _, v := range []int{2, 3, 4} {
		b.PushBack(v)
	}

	l := list.Intersection(&a, &b)
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	// Output:
	// 3
	// 2
}

func ExampleCount() {
	var l list.List[int]
	l.PushBack(3)
	l.PushBack(1)
	l.PushBack(4)
	l.PushBack(1)
	l.PushBack(5)
	l.PushBack(9)
	l.PushBack(2)
	l.PushBack(6)
	l.PushBack(5)
	l.PushBack(3)
	l.PushBack(5)

	cnt := list.Count(&l, 5)
	fmt.Println(cnt)
	// Output:
	// 3
}

func ExampleCountBy() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	l.PushBack(4)
	l.PushBack(5)

	cnt := list.CountBy(&l, func(_, v int) bool { return v > 3 })
	fmt.Println(cnt)
	// Output:
	// 2
}

func ExampleAny() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	l.PushBack(4)
	l.PushBack(5)

	fmt.Println(list.Any(&l, 5))
	fmt.Println(list.Any(&l, 6))
	// Output:
	// true
	// false
}

func ExampleAnyBy() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	l.PushBack(4)
	l.PushBack(5)

	fmt.Println(list.AnyBy(&l, func(_, v int) bool { return v > 3 }))
	fmt.Println(list.AnyBy(&l, func(_, v int) bool { return v > 5 }))
	// Output:
	// true
	// false
}

func ExampleAll() {
	var l list.List[int]
	l.PushBack(5)
	l.PushBack(5)
	l.PushBack(5)
	l.PushBack(5)
	l.PushBack(5)

	fmt.Println(list.All(&l, 5))
	fmt.Println(list.Any(&l, 6))
	// Output:
	// true
	// false
}

func ExampleAllBy() {
	var l list.List[int]
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	l.PushBack(4)
	l.PushBack(5)

	fmt.Println(list.AllBy(&l, func(_, v int) bool { return v > 0 }))
	fmt.Println(list.AllBy(&l, func(_, v int) bool { return v > 3 }))
	// Output:
	// true
	// false
}
