package switcher

import (
	"testing"

	"github.com/johndolan615/wtfkey/desktop/config"
)

func TestDetector(t *testing.T) {
	cfg := config.Default()
	d, err := NewDetector(&cfg)
	if err != nil {
		t.Fatalf("NewDetector failed: %v", err)
	}

	tests := []struct {
		input         string
		wantWrong     bool
		wantCorrected string
	}{
		{"ghbdtn", true, "привет"},   // EN typed, should be RU "привет"
		{"привет", false, ""},        // Valid RU word
		{"hello", false, ""},         // Valid EN word
		{"ab", false, ""},            // Too short (default min is 3)
		{"руддщ", true, "hello"},     // RU typed, should be EN "hello"
	}

	for _, tt := range tests {
		wrong, corrected := d.Check(tt.input)
		if wrong != tt.wantWrong {
			t.Errorf("Check(%q) wrong = %v; want %v", tt.input, wrong, tt.wantWrong)
		}
		if corrected != tt.wantCorrected {
			t.Errorf("Check(%q) corrected = %q; want %q", tt.input, corrected, tt.wantCorrected)
		}
	}
}

func TestDetectorMinWordLength(t *testing.T) {
	cfg := config.Default()
	cfg.Detection.MinWordLength = 5 // Change minimum length

	d, err := NewDetector(&cfg)
	if err != nil {
		t.Fatalf("NewDetector failed: %v", err)
	}

	// "ghb" is 3 chars, should be rejected with min=5
	wrong, _ := d.Check("ghb")
	if wrong {
		t.Error("Check should reject words shorter than MinWordLength")
	}
}
