package copier_test

import (
	"errors"
	"testing"

	"github.com/jinzhu/copier"
)

func TestCopyRejectsNumericOverflow(t *testing.T) {
	source := int(130)
	destination := int8(7)

	err := copier.Copy(&destination, source)
	if !errors.Is(err, copier.ErrNotSupported) {
		t.Fatalf("Copy() error = %v, want ErrNotSupported", err)
	}
	if destination != 7 {
		t.Fatalf("destination = %d, want unchanged value 7", destination)
	}
}

func TestCopyRejectsNumericOverflowInStructField(t *testing.T) {
	source := struct{ Count int }{Count: 130}
	destination := struct{ Count int8 }{Count: 7}

	err := copier.Copy(&destination, source)
	if !errors.Is(err, copier.ErrNotSupported) {
		t.Fatalf("Copy() error = %v, want ErrNotSupported", err)
	}
	if destination.Count != 7 {
		t.Fatalf("destination.Count = %d, want unchanged value 7", destination.Count)
	}
}

func TestCopyAllowsNumericConversionWithinRange(t *testing.T) {
	source := int(127)
	var destination int8

	if err := copier.Copy(&destination, source); err != nil {
		t.Fatalf("Copy() error = %v", err)
	}
	if destination != 127 {
		t.Fatalf("destination = %d, want 127", destination)
	}
}
