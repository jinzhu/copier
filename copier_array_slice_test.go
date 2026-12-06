package copier_test

import (
	"reflect"
	"testing"

	"github.com/jinzhu/copier"
)

// TestCopyArraySlice covers copying between array and slice values, in both
// directions, and between arrays of different lengths (see issue #127: a
// two-dimensional array copy panicked on older releases, and the array/slice
// combinations below were silently dropped or panicked on master).
//
// Before the fix:
//   - copying an array into a slice silently copied nothing (dst kept its
//     old contents), in 1D and 2D;
//   - copying an array into an array of another length silently copied
//     nothing;
//   - copying a slice shorter than the destination array panicked in
//     reflect.Convert ("cannot convert slice with length ... to array
//     with length ...").
//
// After the fix all of them copy element by element, like the builtin
// copy(): copying stops at the shorter side, a longer destination slice
// is truncated to the source length, and the untouched tail of a longer
// destination array keeps its previous values.
func TestCopyArraySlice(t *testing.T) {
	t.Run("array to slice", func(t *testing.T) {
		type S struct{ A [3]int }
		type D struct{ A []int }
		src := S{A: [3]int{1, 2, 3}}
		dst := D{A: []int{9, 9, 9, 9}}
		if err := copier.Copy(&dst, &src); err != nil {
			t.Fatalf("Copy returned error: %v", err)
		}
		if !reflect.DeepEqual(dst.A, []int{1, 2, 3}) {
			t.Fatalf("got %+v, want [1 2 3]", dst.A)
		}
	})

	t.Run("slice to array shorter", func(t *testing.T) {
		type S struct{ A []int }
		type D struct{ A [3]int }
		src := S{A: []int{1, 2}}
		dst := D{A: [3]int{9, 9, 9}}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Copy panicked: %v", r)
				}
			}()
			if err := copier.Copy(&dst, &src); err != nil {
				t.Fatalf("Copy returned error: %v", err)
			}
		}()
		if dst.A != [3]int{1, 2, 9} {
			t.Fatalf("got %+v, want [1 2 9]", dst.A)
		}
	})

	t.Run("slice to array longer", func(t *testing.T) {
		type S struct{ A []int }
		type D struct{ A [3]int }
		src := S{A: []int{1, 2, 3, 4}}
		var dst D
		if err := copier.Copy(&dst, &src); err != nil {
			t.Fatalf("Copy returned error: %v", err)
		}
		if dst.A != [3]int{1, 2, 3} {
			t.Fatalf("got %+v, want [1 2 3]", dst.A)
		}
	})

	t.Run("array to array shorter", func(t *testing.T) {
		type S struct{ A [2]int }
		type D struct{ A [3]int }
		src := S{A: [2]int{1, 2}}
		dst := D{A: [3]int{9, 9, 9}}
		if err := copier.Copy(&dst, &src); err != nil {
			t.Fatalf("Copy returned error: %v", err)
		}
		if dst.A != [3]int{1, 2, 9} {
			t.Fatalf("got %+v, want [1 2 9]", dst.A)
		}
	})

	t.Run("array to array longer", func(t *testing.T) {
		type S struct{ A [3]int }
		type D struct{ A [2]int }
		src := S{A: [3]int{1, 2, 3}}
		var dst D
		if err := copier.Copy(&dst, &src); err != nil {
			t.Fatalf("Copy returned error: %v", err)
		}
		if dst.A != [2]int{1, 2} {
			t.Fatalf("got %+v, want [1 2]", dst.A)
		}
	})

	t.Run("2d array to 2d slice", func(t *testing.T) {
		type S struct{ A [2][3]int }
		type D struct{ A [][]int }
		src := S{A: [2][3]int{{1, 2, 3}, {4, 5, 6}}}
		var dst D
		if err := copier.Copy(&dst, &src); err != nil {
			t.Fatalf("Copy returned error: %v", err)
		}
		if !reflect.DeepEqual(dst.A, [][]int{{1, 2, 3}, {4, 5, 6}}) {
			t.Fatalf("got %+v, want [[1 2 3] [4 5 6]]", dst.A)
		}
	})

	t.Run("2d slice to 2d array", func(t *testing.T) {
		type S struct{ A [][]int }
		type D struct{ A [2][3]int }
		src := S{A: [][]int{{1, 2, 3}, {4, 5, 6}}}
		var dst D
		if err := copier.Copy(&dst, &src); err != nil {
			t.Fatalf("Copy returned error: %v", err)
		}
		if dst.A != [2][3]int{{1, 2, 3}, {4, 5, 6}} {
			t.Fatalf("got %+v, want [[1 2 3] [4 5 6]]", dst.A)
		}
	})

	t.Run("top level array to slice", func(t *testing.T) {
		src := [3]int{1, 2, 3}
		var dst []int
		if err := copier.Copy(&dst, &src); err != nil {
			t.Fatalf("Copy returned error: %v", err)
		}
		if !reflect.DeepEqual(dst, []int{1, 2, 3}) {
			t.Fatalf("got %+v, want [1 2 3]", dst)
		}
	})

	t.Run("top level slice to array", func(t *testing.T) {
		src := []int{1, 2}
		dst := [3]int{9, 9, 9}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Copy panicked: %v", r)
				}
			}()
			if err := copier.Copy(&dst, &src); err != nil {
				t.Fatalf("Copy returned error: %v", err)
			}
		}()
		if dst != [3]int{1, 2, 9} {
			t.Fatalf("got %+v, want [1 2 9]", dst)
		}
	})
}
