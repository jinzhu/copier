package copier

import (
	"testing"
)

// Test case for issue where case-insensitive field matching
// fails when there are both exported and unexported fields with similar names
func TestCaseInsensitiveFieldMatching(t *testing.T) {
	// Simulate protobuf generated struct with both unexported 'state' and exported 'State' fields
	type ProtoStruct struct {
		state      uint32
		PageNumber int32 `json:"pageNumber"`
		State      int32 `json:"state"`
	}

	type SourceStruct struct {
		PageNumber int32 `json:"pageNumber"`
		State      int32 `json:"state"`
	}

	source := SourceStruct{
		PageNumber: 1,
		State:      99,
	}

	dest := &ProtoStruct{}

	err := Copy(dest, &source)
	if err != nil {
		t.Fatalf("Copy failed: %v", err)
	}

	// Verify that the exported State field was copied correctly
	if dest.State != source.State {
		t.Errorf("State field not copied correctly. Expected: %d, Got: %d", source.State, dest.State)
	}

	if dest.state != 0 {
		t.Errorf("unexported field state should remain zero, got: %d", dest.state)
	}

	if dest.PageNumber != source.PageNumber {
		t.Errorf("PageNumber field not copied correctly. Expected: %d, Got: %d", source.PageNumber, dest.PageNumber)
	}
}

// Test that exact case matching still works
func TestExactCaseMatching(t *testing.T) {
	type Source struct {
		Name string
		Age  int
	}

	type Dest struct {
		Name string
		Age  int
	}

	source := Source{Name: "John", Age: 30}
	dest := &Dest{}

	err := Copy(dest, &source)
	if err != nil {
		t.Fatalf("Copy failed: %v", err)
	}

	if dest.Name != source.Name || dest.Age != source.Age {
		t.Errorf("Fields not copied correctly. Expected: %+v, Got: %+v", source, *dest)
	}
}

func TestCaseInsensitiveMatchingWithEmbeddedField(t *testing.T) {
	type Embedded struct {
		Name string
	}

	type Dest struct {
		name string
		Embedded
	}

	type Source struct {
		NAME string
	}

	source := Source{
		NAME: "John",
	}

	dest := &Dest{}

	err := CopyWithOption(dest, &source, Option{
		CaseSensitive: false,
	})
	if err != nil {
		t.Fatalf("Copy failed: %v", err)
	}

	if dest.Name != source.NAME {
		t.Fatalf("embedded promoted field not copied correctly. expected %q, got %q", source.NAME, dest.Name)
	}

	if dest.Embedded.Name != source.NAME {
		t.Fatalf("embedded field not copied correctly. expected %q, got %q", source.NAME, dest.Embedded.Name)
	}
	if dest.name != "" {
		t.Fatalf("unexported field should not be copied, got %q", dest.name)
	}
}

func TestCaseInsensitivePromotedPointer(t *testing.T) {
	type User struct {
		UserId int
	}
	type Details struct {
		*User
	}
	type Dest struct {
		*Details
	}
	type Source struct {
		UserID int
	}

	var dst []Dest
	if err := CopyWithOption(&dst, []Source{{1}, {}, {3}}, Option{IgnoreEmpty: true}); err != nil {
		t.Fatal(err)
	}
	if len(dst) != 3 || dst[0].Details == nil || dst[0].User == nil || dst[0].UserId != 1 ||
		dst[1].Details != nil || dst[2].Details == nil || dst[2].User == nil || dst[2].UserId != 3 {
		t.Fatalf("unexpected destinations: %+v", dst)
	}

	var strict Dest
	if err := CopyWithOption(&strict, Source{2}, Option{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if strict.Details != nil {
		t.Fatal("case-sensitive lookup initialized a non-matching path")
	}
}

func TestCaseInsensitiveOnlyInitializesSelectedField(t *testing.T) {
	type Other struct {
		UserID int
	}
	type Dest struct {
		UserId int
		*Other
	}
	var dst Dest
	if err := Copy(&dst, struct{ USERID int }{42}); err != nil {
		t.Fatal(err)
	}
	if dst.UserId != 42 || dst.Other != nil {
		t.Fatalf("expected only the first exported match, got %+v", dst)
	}
}
