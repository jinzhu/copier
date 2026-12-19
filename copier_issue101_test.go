package copier_test

import (
	"testing"

	"github.com/jinzhu/copier"
)

func TestCopyWithOptionPreservesNonEmptyFieldsInNestedMapStruct(t *testing.T) {
	oldValue, newValue := "old", "new"
	source := struct {
		Values map[string]struct {
			Current *string
			Keep    *string
		}
	}{
		Values: map[string]struct {
			Current *string
			Keep    *string
		}{"entry": {Current: &newValue}},
	}
	destination := struct {
		Values map[string]struct {
			Current *string
			Keep    *string
		}
	}{
		Values: map[string]struct {
			Current *string
			Keep    *string
		}{"entry": {Current: &oldValue, Keep: &oldValue}},
	}

	if err := copier.CopyWithOption(&destination, source, copier.Option{IgnoreEmpty: true, DeepCopy: true}); err != nil {
		t.Fatalf("CopyWithOption() error = %v", err)
	}

	entry := destination.Values["entry"]
	if entry.Current == nil || *entry.Current != newValue {
		t.Fatalf("Current = %v, want %q", entry.Current, newValue)
	}
	if entry.Keep == nil || *entry.Keep != oldValue {
		t.Fatalf("Keep = %v, want %q", entry.Keep, oldValue)
	}
}
