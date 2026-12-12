package model

import (
	"encoding/json"
	"testing"
)

func TestDecimalJSON(t *testing.T) {
	var v struct{ Price *Decimal }
	for in, want := range map[string]string{`{"Price":3500}`: "3500", `{"Price":"12.50"}`: "12.50", `{"Price":null}`: ""} {
		v.Price = nil
		if err := json.Unmarshal([]byte(in), &v); err != nil {
			t.Fatal(in, err)
		}
		got := ""
		if v.Price != nil {
			got = string(*v.Price)
		}
		if got != want {
			t.Fatalf("%s → %q, want %q", in, got, want)
		}
	}
	if err := json.Unmarshal([]byte(`{"Price":"Бесплатно"}`), &v); err == nil {
		t.Fatal("non-numeric price accepted")
	}
	d := Decimal("3500.00")
	out, _ := json.Marshal(struct{ Price *Decimal }{&d})
	if string(out) != `{"Price":3500.00}` {
		t.Fatal(string(out))
	}
	if Decimal("-1").Sign() != -1 || Decimal("0.00").Sign() != 0 {
		t.Fatal("sign")
	}
}
