package hi_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/shogo82148/hi"
)

func TestBefore(t *testing.T) {
	t.Run("invokes f less than n times", func(t *testing.T) {
		calls := 0
		f := hi.Before(4, func() {
			calls++
		})

		for range 10 {
			f()
		}
		if calls != 3 {
			t.Errorf("want 3 calls, got %d", calls)
		}
	})

	t.Run("never invokes f when n <= 1", func(t *testing.T) {
		for _, n := range []int{-5, 0, 1} {
			calls := 0
			f := hi.Before(n, func() {
				calls++
			})
			f()
			f()
			if calls != 0 {
				t.Errorf("n=%d: want 0 calls, got %d", n, calls)
			}
		}
	})

	t.Run("concurrent safety", func(t *testing.T) {
		var calls atomic.Int32
		f := hi.Before(5, func() {
			calls.Add(1)
		})

		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				f()
			}()
		}
		wg.Wait()

		if got := calls.Load(); got != 4 {
			t.Errorf("want 4 calls, got %d", got)
		}
	})
}

func TestBeforeValue(t *testing.T) {
	t.Run("invokes f less than n times and caches last result", func(t *testing.T) {
		calls := 0
		f := hi.BeforeValue(4, func() int {
			calls++
			return calls * 10
		})

		want := []int{10, 20, 30, 30, 30}
		for i, w := range want {
			if got := f(); got != w {
				t.Errorf("call %d: want %d, got %d", i+1, w, got)
			}
		}
		if calls != 3 {
			t.Errorf("want 3 calls, got %d", calls)
		}
	})

	t.Run("returns zero value when n <= 1", func(t *testing.T) {
		for _, n := range []int{-1, 0, 1} {
			calls := 0
			f := hi.BeforeValue(n, func() string {
				calls++
				return "called"
			})
			if got := f(); got != "" {
				t.Errorf("n=%d: want empty string, got %q", n, got)
			}
			if calls != 0 {
				t.Errorf("n=%d: want 0 calls, got %d", n, calls)
			}
		}
	})

	t.Run("concurrent safety", func(t *testing.T) {
		var calls atomic.Int32
		f := hi.BeforeValue(4, func() int32 {
			return calls.Add(1)
		})

		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				v := f()
				if v < 1 || v > 3 {
					t.Errorf("unexpected value %d", v)
				}
			}()
		}
		wg.Wait()

		if got := calls.Load(); got != 3 {
			t.Errorf("want 3 calls, got %d", got)
		}
		if got := f(); got != 3 {
			t.Errorf("want final cached value 3, got %d", got)
		}
	})
}

func TestBeforeValues(t *testing.T) {
	t.Run("invokes f less than n times and caches last results", func(t *testing.T) {
		sentinel := errors.New("last error")
		calls := 0
		f := hi.BeforeValues(3, func() (int, error) {
			calls++
			if calls == 2 {
				return 2, sentinel
			}
			return calls, nil
		})

		v1, err1 := f()
		if v1 != 1 || err1 != nil {
			t.Fatalf("call 1: got (%d, %v), want (1, nil)", v1, err1)
		}
		v2, err2 := f()
		if v2 != 2 || !errors.Is(err2, sentinel) {
			t.Fatalf("call 2: got (%d, %v), want (2, %v)", v2, err2, sentinel)
		}
		v3, err3 := f()
		if v3 != 2 || !errors.Is(err3, sentinel) {
			t.Fatalf("call 3: got (%d, %v), want (2, %v)", v3, err3, sentinel)
		}
		if calls != 2 {
			t.Errorf("want 2 calls, got %d", calls)
		}
	})

	t.Run("returns zero values when n <= 1", func(t *testing.T) {
		for _, n := range []int{-2, 0, 1} {
			calls := 0
			f := hi.BeforeValues(n, func() (int, string) {
				calls++
				return 1, "ok"
			})
			v1, v2 := f()
			if v1 != 0 || v2 != "" {
				t.Errorf("n=%d: got (%d, %q), want (0, \"\")", n, v1, v2)
			}
			if calls != 0 {
				t.Errorf("n=%d: want 0 calls, got %d", n, calls)
			}
		}
	})

	t.Run("concurrent safety", func(t *testing.T) {
		var calls atomic.Int32
		f := hi.BeforeValues(3, func() (int32, bool) {
			return calls.Add(1), true
		})

		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				v, ok := f()
				if !ok || v < 1 || v > 2 {
					t.Errorf("unexpected result (%d, %t)", v, ok)
				}
			}()
		}
		wg.Wait()

		if got := calls.Load(); got != 2 {
			t.Errorf("want 2 calls, got %d", got)
		}
		if v, ok := f(); v != 2 || !ok {
			t.Errorf("want final cached (2, true), got (%d, %t)", v, ok)
		}
	})
}
