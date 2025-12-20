package switcher

import "testing"

func TestConverter(t *testing.T) {
	c := NewConverter()

	tests := []struct {
		input string
		from  string
		to    string
		want  string
	}{
		{"ghbdtn", "en", "ru", "привет"},
		{"привет", "ru", "en", "ghbdtn"},
		{"hello", "en", "ru", "руддщ"},
		{"123", "en", "ru", "123"}, // numbers preserved
	}

	for _, tt := range tests {
		got := c.Convert(tt.input, tt.from, tt.to)
		if got != tt.want {
			t.Errorf("Convert(%q, %s, %s) = %q; want %q",
				tt.input, tt.from, tt.to, got, tt.want)
		}
	}
}

func TestEnToRu(t *testing.T) {
	c := NewConverter()
	got := c.EnToRu("ghbdtn")
	want := "привет"
	if got != want {
		t.Errorf("EnToRu(%q) = %q; want %q", "ghbdtn", got, want)
	}
}

func TestRuToEn(t *testing.T) {
	c := NewConverter()
	got := c.RuToEn("привет")
	want := "ghbdtn"
	if got != want {
		t.Errorf("RuToEn(%q) = %q; want %q", "привет", got, want)
	}
}
