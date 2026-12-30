package copier_test

import (
	"encoding/json"
	"testing"

	"github.com/jinzhu/copier"
)

func BenchmarkCopyStruct(b *testing.B) {
	var fakeAge int32 = 12
	user := User{Name: "Jinzhu", Nickname: "jinzhu", Age: 18, FakeAge: &fakeAge, Role: "Admin", Notes: []string{"hello world", "welcome"}, flags: []byte{'x'}}
	for x := 0; x < b.N; x++ {
		copier.Copy(&Employee{}, &user)
	}
}

func BenchmarkNamaCopy(b *testing.B) {
	var fakeAge int32 = 12
	user := User{Name: "Jinzhu", Nickname: "jinzhu", Age: 18, FakeAge: &fakeAge, Role: "Admin", Notes: []string{"hello world", "welcome"}, flags: []byte{'x'}}
	for x := 0; x < b.N; x++ {
		employee := &Employee{
			Name:      user.Name,
			NickName:  &user.Nickname,
			Age:       int64(user.Age),
			FakeAge:   int(*user.FakeAge),
			DoubleAge: user.DoubleAge(),
		}

		for _, note := range user.Notes {
			employee.Notes = append(employee.Notes, &note)
		}
		employee.Role(user.Role)
	}
}

func BenchmarkJsonMarshalCopy(b *testing.B) {
	var fakeAge int32 = 12
	user := User{Name: "Jinzhu", Nickname: "jinzhu", Age: 18, FakeAge: &fakeAge, Role: "Admin", Notes: []string{"hello world", "welcome"}, flags: []byte{'x'}}
	for x := 0; x < b.N; x++ {
		data, _ := json.Marshal(user)
		var employee Employee
		json.Unmarshal(data, &employee)

		employee.DoubleAge = user.DoubleAge()
		employee.Role(user.Role)
	}
}

// Mix exact names, case-insensitive matches and fields absent from the destination.
func BenchmarkCopyFieldLookup(b *testing.B) {
	type Source struct {
		UserID, OrderID, TenantID, ProductID, SellerID, CampaignID int
		Name, Email, AvatarURL, HomeURL, InternalNote, RequestID   string
	}
	type Dest struct {
		UserId, OrderId, TenantId, ProductId, SellerId, CampaignId int
		Name, Email, AvatarUrl, HomeUrl                            string
	}
	src := make([]Source, 256)
	for i := range src {
		src[i] = Source{UserID: i + 1, Name: "Alice", HomeURL: "home"}
	}
	b.Run("Single", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var dst Dest
			if err := copier.Copy(&dst, &src[0]); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Batch", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var dst []Dest
			if err := copier.Copy(&dst, &src); err != nil {
				b.Fatal(err)
			}
		}
	})
}
