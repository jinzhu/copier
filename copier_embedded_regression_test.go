package copier_test

import (
	"testing"

	"github.com/jinzhu/copier"
)

type embeddedRegressionFields struct{ Count int }
type embeddedRegressionGetter struct{ Name string }

func (embeddedRegressionGetter) Count() int { return 9 }

func TestCopyContinuesPastNilPrivateEmbeddedPointer(t *testing.T) {
	type dst struct {
		*embeddedRegressionFields
		Name string
	}
	cases := []struct {
		name string
		src  interface{}
	}{
		{"exact", struct {
			embeddedRegressionFields
			Name string
		}{embeddedRegressionFields{9}, "Ada"}},
		{"folded", struct {
			COUNT int
			Name  string
		}{9, "Ada"}},
		{"method", embeddedRegressionGetter{Name: "Ada"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := dst{Name: "before"}
			if err := copier.Copy(&got, tc.src); err != nil {
				t.Fatal(err)
			}
			if got.embeddedRegressionFields != nil || got.Name != "Ada" {
				t.Fatalf("got %+v; expected nil embedding and Name Ada", got)
			}
		})
	}
}

func TestCopyUsesOnlyVisibleFieldTags(t *testing.T) {
	type shadowed struct {
		Name string `copier:"Alias"`
	}
	type hiddenID struct {
		ID int `copier:"-"`
	}
	src := struct {
		shadowed
		Name string
		ID   int
	}{Name: "Ada", ID: 7}
	var dest struct {
		hiddenID
		Name  string
		Alias string
		ID    int
	}
	if err := copier.Copy(&dest, src); err != nil {
		t.Fatal(err)
	}
	if dest.Name != "Ada" || dest.Alias != "" || dest.ID != 7 {
		t.Fatalf("got %+v; want Name Ada and ID 7", dest)
	}
}

func TestCopyAmbiguousPromotedFieldTagsIgnored(t *testing.T) {
	type A struct {
		ID int `copier:"Alias"`
	}
	type B struct{ ID int }
	src := struct {
		A
		B
		Alias int
	}{A: A{1}, B: B{2}, Alias: 9}
	var dest struct {
		ID    int
		Alias int
	}
	if err := copier.Copy(&dest, src); err != nil {
		t.Fatal(err)
	}
	if dest.ID != 0 || dest.Alias != 9 {
		t.Fatalf("got %+v", dest)
	}
}
