package hi_test

import (
	"fmt"

	"github.com/shogo82148/hi"
)

func ExampleNegate() {
	f := func(v int) bool { return v > 3 }
	g := hi.Negate(f)

	for i := range 5 {
		fmt.Printf("%d: %t, %t\n", i, f(i), g(i))
	}

	// Output:
	// 0: false, true
	// 1: false, true
	// 2: false, true
	// 3: false, true
	// 4: true, false
}

func ExampleNegate2() {
	f := func(a, b int) bool { return a > b }
	g := hi.Negate2(f)

	for i := range 5 {
		fmt.Printf("%d: %t, %t\n", i, f(i, 3), g(i, 3))
	}

	// Output:
	// 0: false, true
	// 1: false, true
	// 2: false, true
	// 3: false, true
	// 4: true, false
}

// Example of Negate with Filter.
func ExampleNegate2_filter() {
	filter := func(_, v int) bool { return v > 3 }
	negate := hi.Negate2(filter)
	fmt.Println(hi.Filter([]int{1, 2, 3, 4, 5}, negate))

	// Output:
	// [1 2 3]
}

func ExampleBefore() {
	count := 0
	f := hi.Before(3, func() {
		count++
	})

	for range 5 {
		f()
	}
	fmt.Println(count)

	// Output:
	// 2
}

func ExampleBeforeValue() {
	count := 0
	f := hi.BeforeValue(3, func() int {
		count++
		return count * 10
	})

	for range 5 {
		fmt.Println(f())
	}

	// Output:
	// 10
	// 20
	// 20
	// 20
	// 20
}

func ExampleBeforeValues() {
	count := 0
	f := hi.BeforeValues(3, func() (int, string) {
		count++
		return count, fmt.Sprintf("call-%d", count)
	})

	for range 4 {
		n, label := f()
		fmt.Println(n, label)
	}

	// Output:
	// 1 call-1
	// 2 call-2
	// 2 call-2
	// 2 call-2
}
