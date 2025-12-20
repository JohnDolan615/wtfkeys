package switcher

import (
	"unicode"

	"github.com/johndolan615/wtfkey/desktop/config"
	"github.com/johndolan615/wtfkey/desktop/dictionary"
)

// Detector checks if text was typed in the wrong keyboard layout
type Detector struct {
	cfg       *config.Config
	converter *Converter
	dictRu    *dictionary.Dictionary
	dictEn    *dictionary.Dictionary
}

// NewDetector creates a new Detector with loaded dictionaries
func NewDetector(cfg *config.Config) (*Detector, error) {
	dictRu, err := dictionary.Load("ru")
	if err != nil {
		return nil, err
	}

	dictEn, err := dictionary.Load("en")
	if err != nil {
		return nil, err
	}

	return &Detector{
		cfg:       cfg,
		converter: NewConverter(),
		dictRu:    dictRu,
		dictEn:    dictEn,
	}, nil
}

// Check detects if text was typed in the wrong layout
// Returns (true, corrected) if wrong layout detected, (false, "") otherwise
func (d *Detector) Check(text string) (wrong bool, corrected string) {
	if len(text) < d.cfg.Detection.MinWordLength {
		return false, ""
	}

	script := detectScript(text)

	if script == "latin" {
		// Text is in Latin script, check if it should be Russian
		// "ghbdtn" → "привет"
		converted := d.converter.EnToRu(text)
		if d.dictRu.Contains(converted) && !d.dictEn.Contains(text) {
			return true, converted
		}
	} else if script == "cyrillic" {
		// Text is in Cyrillic script, check if it should be English
		// "руддщ" → "hello"
		converted := d.converter.RuToEn(text)
		if d.dictEn.Contains(converted) && !d.dictRu.Contains(text) {
			return true, converted
		}
	}

	return false, ""
}

// detectScript returns "latin", "cyrillic", or "mixed" based on the text
func detectScript(text string) string {
	latinCount := 0
	cyrillicCount := 0

	for _, r := range text {
		if unicode.Is(unicode.Latin, r) {
			latinCount++
		} else if unicode.Is(unicode.Cyrillic, r) {
			cyrillicCount++
		}
	}

	if latinCount > 0 && cyrillicCount == 0 {
		return "latin"
	}
	if cyrillicCount > 0 && latinCount == 0 {
		return "cyrillic"
	}
	return "mixed"
}
