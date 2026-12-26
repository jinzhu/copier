package copier

import "testing"

func TestCopyMapWithNestedPointerValues(t *testing.T) {
	type source struct {
		Value int
	}
	type destination struct {
		Value int
	}

	value := &source{Value: 42}
	src := map[string]**source{"value": &value}
	var dst map[string]**destination

	if err := Copy(&dst, src); err != nil {
		t.Fatalf("Copy returned an error: %v", err)
	}

	if dst["value"] == nil || *dst["value"] == nil {
		t.Fatal("Copy produced a nil nested pointer")
	}
	if got := (**dst["value"]).Value; got != 42 {
		t.Fatalf("Copy produced Value %d, want 42", got)
	}
}
