package dictionary

import (
	"bufio"
	"embed"
	"strings"
)

//go:embed assets/dictionaries/*.txt
var dictFS embed.FS

// Dictionary holds a set of words for a specific language
type Dictionary struct {
	words map[string]bool
	lang  string
}

// Load reads a dictionary file for the specified language
func Load(lang string) (*Dictionary, error) {
	path := "assets/dictionaries/" + lang + "_common.txt"
	file, err := dictFS.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	d := &Dictionary{
		words: make(map[string]bool),
		lang:  lang,
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		word := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if word != "" && !strings.HasPrefix(word, "#") {
			d.words[word] = true
		}
	}

	return d, scanner.Err()
}

// Contains checks if a word exists in the dictionary (case-insensitive)
func (d *Dictionary) Contains(word string) bool {
	return d.words[strings.ToLower(word)]
}

// Size returns the number of words in the dictionary
func (d *Dictionary) Size() int {
	return len(d.words)
}
