package json5_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/KevinWang15/go-json5"
)

func TestUnmarshalPointerElements(t *testing.T) {
	type record struct {
		Names []*string
	}
	input := []byte(`{"Names":["one",null,"two","one"]}`)
	var got, want record
	if err := json.Unmarshal(input, &want); err != nil {
		t.Fatal(err)
	}
	if err := json5.Unmarshal(input, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if got.Names[0] == got.Names[3] {
		t.Fatal("equal strings must have independent storage")
	}
}

func TestUnmarshalReusesPointerAndClearsItOnNull(t *testing.T) {
	type item struct{ N int }
	existing := &item{N: 1}
	dst := existing
	if err := json5.Unmarshal([]byte(`{N: 2,}`), &dst); err != nil {
		t.Fatal(err)
	}
	if dst != existing || existing.N != 2 {
		t.Fatalf("existing item was not updated in place: %+v", dst)
	}
	if err := json5.Unmarshal([]byte("null"), &dst); err != nil || dst != nil {
		t.Fatalf("decoding null: dst = %+v, err = %v", dst, err)
	}
}
