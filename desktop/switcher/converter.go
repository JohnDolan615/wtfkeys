package switcher

import "strings"

// Converter handles text conversion between keyboard layouts
type Converter struct{}

// NewConverter creates a new Converter instance
func NewConverter() *Converter {
	return &Converter{}
}

// Convert transforms text from one keyboard layout to another
func (c *Converter) Convert(text string, from, to string) string {
	m := c.getMap(from, to)
	if m == nil {
		return text
	}

	var result strings.Builder
	for _, r := range text {
		if mapped, ok := m[r]; ok {
			result.WriteRune(mapped)
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// EnToRu converts English layout text to Russian
func (c *Converter) EnToRu(text string) string {
	return c.Convert(text, "en", "ru")
}

// RuToEn converts Russian layout text to English
func (c *Converter) RuToEn(text string) string {
	return c.Convert(text, "ru", "en")
}

// getMap returns the appropriate mapping for the given conversion direction
func (c *Converter) getMap(from, to string) map[rune]rune {
	if from == "en" && to == "ru" {
		return enToRu
	}
	if from == "ru" && to == "en" {
		return ruToEn
	}
	return nil
}
