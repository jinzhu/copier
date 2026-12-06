package copier_test

import (
	"testing"

	"github.com/jinzhu/copier"
)

type issue212Detail struct {
	Note string
}

type issue212Address struct {
	Street string
	City   string
	detail *issue212Detail
}

type issue212Person struct {
	Name string
	Age  int
	addr *issue212Address
}

func TestIssue212DeepCopyUnexportedPointerField(t *testing.T) {
	src := issue212Person{Name: "a", Age: 1, addr: &issue212Address{Street: "s", City: "c"}}
	var dst issue212Person
	if err := copier.CopyWithOption(&dst, &src, copier.Option{DeepCopy: true}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dst.addr == nil {
		t.Fatalf("unexported pointer field was not copied")
	}
	if dst.addr == src.addr {
		t.Fatalf("unexported pointer field still shares the source pointer")
	}
	if *dst.addr != *src.addr {
		t.Fatalf("unexported pointer field value mismatch: got %+v, want %+v", *dst.addr, *src.addr)
	}
	dst.addr.City = "d"
	if src.addr.City != "c" {
		t.Fatalf("mutating the copied pointer changed the source: %q", src.addr.City)
	}
}

func TestIssue212DeepCopyUnexportedPointerFieldNested(t *testing.T) {
	src := issue212Person{Name: "a", Age: 1, addr: &issue212Address{Street: "s", City: "c", detail: &issue212Detail{Note: "n"}}}
	var dst issue212Person
	if err := copier.CopyWithOption(&dst, &src, copier.Option{DeepCopy: true}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dst.addr == nil || dst.addr.detail == nil {
		t.Fatalf("nested unexported pointer field was not copied: %+v", dst.addr)
	}
	if dst.addr.detail == src.addr.detail {
		t.Fatalf("nested unexported pointer field still shares the source pointer")
	}
	dst.addr.detail.Note = "m"
	if src.addr.detail.Note != "n" {
		t.Fatalf("mutating the copied nested pointer changed the source: %q", src.addr.detail.Note)
	}
}

func TestIssue212DeepCopyUnexportedPointerFieldNil(t *testing.T) {
	src := issue212Person{Name: "a", Age: 1}
	var dst issue212Person
	if err := copier.CopyWithOption(&dst, &src, copier.Option{DeepCopy: true}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dst.addr != nil {
		t.Fatalf("nil unexported pointer field should stay nil, got %+v", dst.addr)
	}
}

func TestIssue212DeepCopyUnexportedPointerFieldInSlice(t *testing.T) {
	src := []issue212Person{{Name: "a", Age: 1, addr: &issue212Address{Street: "s", City: "c"}}}
	var dst []issue212Person
	if err := copier.CopyWithOption(&dst, &src, copier.Option{DeepCopy: true}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(dst) != 1 || dst[0].addr == nil {
		t.Fatalf("unexported pointer field was not copied: %+v", dst)
	}
	if dst[0].addr == src[0].addr {
		t.Fatalf("unexported pointer field still shares the source pointer")
	}
	dst[0].addr.City = "d"
	if src[0].addr.City != "c" {
		t.Fatalf("mutating the copied pointer changed the source: %q", src[0].addr.City)
	}
}

func TestIssue212ShallowCopyUnexportedPointerField(t *testing.T) {
	src := issue212Person{Name: "a", Age: 1, addr: &issue212Address{Street: "s", City: "c"}}
	var dst issue212Person
	if err := copier.Copy(&dst, &src); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dst.addr != src.addr {
		t.Fatalf("without DeepCopy the unexported pointer field should stay shared, got %+v", dst.addr)
	}
}
