package copier

import "testing"

type nilMapSource struct{ Value int }
type nilMapDestination struct{ Value int }

func TestCopyMapPreservesNilPointerValues(t *testing.T) {
	src := map[string]*nilMapSource{"nil": nil, "value": {Value: 7}}
	var dst map[string]*nilMapDestination

	if err := Copy(&dst, src); err != nil {
		t.Fatalf("Copy returned an error: %v", err)
	}
	if got, ok := dst["nil"]; !ok || got != nil {
		t.Fatalf("nil map value became %#v, want nil", got)
	}
	if got := dst["value"]; got == nil || got.Value != 7 {
		t.Fatalf("non-nil map value became %#v", got)
	}
}
