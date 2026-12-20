package mapindex_test

import (
	"reflect"
	"testing"

	"github.com/TrueHopolok/fah/core/index/mapindex"
)

func TestEncoding(t *testing.T) {
	encoded, err := TestData.MarshalBinary()
	if err != nil {
		t.Fatalf("encoding error: %s", err)
	}
	decoded := &mapindex.MapIndex{}
	err = decoded.UnmarshalBinary(encoded)
	if err != nil {
		t.Fatalf("decoding error: %s", err)
	}
	if reflect.DeepEqual(TestData, decoded) {
		t.Fatal("decoded indexes differ")
	}
	reencoded, err := decoded.MarshalBinary()
	if err != nil {
		t.Fatalf("re-encoding error: %s", err)
	}
	if reflect.DeepEqual(encoded, reencoded) {
		t.Fatal("encoded indexes differ")
	}
}
