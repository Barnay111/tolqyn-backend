package web

import (
	"testing"
)

func TestPickLanguage(t *testing.T) {
	cases := map[string]string{
		"":                      LangRU,
		"kk":                    LangKK,
		"en-US,en;q=0.9":        LangEN,
		"de-DE,de;q=0.9":        LangRU, // unsupported → default
		"de,kk;q=0.5,en;q=0.8":  LangEN,
		"ru-RU,ru;q=0.9,en;q=1": LangRU, // first of equal weight wins
	}
	for header, want := range cases {
		if got := pickLanguage(header); got != want {
			t.Errorf("pickLanguage(%q) = %s, want %s", header, got, want)
		}
	}
}

func TestMsg(t *testing.T) {
	if got := Msg(LangEN, "validation.event.title.size", 250); got != "Title must not exceed 250 characters" {
		t.Fatal(got)
	}
	if got := Msg(LangKK, "Фиксированный текст", 0); got != "Фиксированный текст" {
		t.Fatal(got)
	}
}

func TestNewPage(t *testing.T) {
	p := NewPage([]int{1, 2}, PageParams{Page: 1, Size: 2}, 5)
	if p.TotalPages != 3 || p.First || p.Last {
		t.Fatalf("%+v", p)
	}
	last := NewPage([]int{5}, PageParams{Page: 2, Size: 2}, 5)
	if !last.Last {
		t.Fatalf("%+v", last)
	}
	empty := NewPage[int](nil, PageParams{Page: 0, Size: 20}, 0)
	if empty.Content == nil || !empty.First || !empty.Last || empty.TotalPages != 0 {
		t.Fatalf("%+v", empty)
	}
}

func TestValidator(t *testing.T) {
	s := func(v string) *string { return &v }
	v := NewValidator(LangRU)
	v.Email("ok", s("user@example.kz"), "bad")
	v.Email("named", s("Name <user@example.kz>"), "bad")
	v.Email("spaces", s(" user@example.kz"), "bad")
	v.NotBlank("blank", s("   "), "required")
	v.MaxLen("cyrillic", s("Кызылорда"), 9, "too long") // 9 runes, 18 bytes
	err, ok := v.Err().(*ValidationError)
	if !ok {
		t.Fatal("expected validation error")
	}
	want := map[string]string{"named": "bad", "spaces": "bad", "blank": "required"}
	if len(err.Fields) != len(want) {
		t.Fatalf("fields = %v", err.Fields)
	}
	for k, msg := range want {
		if err.Fields[k] != msg {
			t.Fatalf("fields = %v", err.Fields)
		}
	}
}
