package switcher

import (
	"sync"
	"testing"
	"time"
)

func TestBufferSimpleWord(t *testing.T) {
	var capturedWord string
	var wg sync.WaitGroup
	wg.Add(1)

	buf := NewBuffer(func(word string) {
		capturedWord = word
		wg.Done()
	})

	// Type "hello "
	for _, r := range "hello" {
		buf.Add(r)
	}
	buf.Add(' ') // Word boundary

	// Wait for callback
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if capturedWord != "hello" {
			t.Errorf("expected 'hello', got %q", capturedWord)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("callback not called within timeout")
	}

	// Buffer should be cleared after word boundary
	if buf.Current() != "" {
		t.Errorf("buffer should be empty after word boundary, got %q", buf.Current())
	}
}

func TestBufferBackspace(t *testing.T) {
	var capturedWord string
	var wg sync.WaitGroup
	wg.Add(1)

	buf := NewBuffer(func(word string) {
		capturedWord = word
		wg.Done()
	})

	// Type "abc", backspace, type "d "
	buf.Add('a')
	buf.Add('b')
	buf.Add('c')
	buf.Backspace() // Remove 'c'
	buf.Add('d')
	buf.Add(' ') // Word boundary

	// Wait for callback
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if capturedWord != "abd" {
			t.Errorf("expected 'abd', got %q", capturedWord)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("callback not called within timeout")
	}
}

func TestBufferPunctuationBoundary(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		boundary  rune
		wantWord  string
	}{
		{"period", "hi", '.', "hi"},
		{"comma", "test", ',', "test"},
		{"exclamation", "wow", '!', "wow"},
		{"question", "what", '?', "what"},
		{"semicolon", "code", ';', "code"},
		{"colon", "time", ':', "time"},
		{"open paren", "func", '(', "func"},
		{"close paren", "end", ')', "end"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedWord string
			var wg sync.WaitGroup
			wg.Add(1)

			buf := NewBuffer(func(word string) {
				capturedWord = word
				wg.Done()
			})

			for _, r := range tt.input {
				buf.Add(r)
			}
			buf.Add(tt.boundary)

			// Wait for callback
			done := make(chan struct{})
			go func() {
				wg.Wait()
				close(done)
			}()

			select {
			case <-done:
				if capturedWord != tt.wantWord {
					t.Errorf("expected %q, got %q", tt.wantWord, capturedWord)
				}
			case <-time.After(100 * time.Millisecond):
				t.Error("callback not called within timeout")
			}
		})
	}
}

func TestBufferCurrent(t *testing.T) {
	buf := NewBuffer(nil)

	buf.Add('t')
	buf.Add('e')
	buf.Add('s')
	buf.Add('t')

	if buf.Current() != "test" {
		t.Errorf("expected 'test', got %q", buf.Current())
	}
}

func TestBufferLen(t *testing.T) {
	buf := NewBuffer(nil)

	if buf.Len() != 0 {
		t.Errorf("expected length 0, got %d", buf.Len())
	}

	buf.Add('a')
	buf.Add('b')
	buf.Add('c')

	if buf.Len() != 3 {
		t.Errorf("expected length 3, got %d", buf.Len())
	}

	buf.Backspace()

	if buf.Len() != 2 {
		t.Errorf("expected length 2, got %d", buf.Len())
	}
}

func TestBufferClear(t *testing.T) {
	callCount := 0
	buf := NewBuffer(func(word string) {
		callCount++
	})

	buf.Add('a')
	buf.Add('b')
	buf.Add('c')
	buf.Clear()

	if buf.Current() != "" {
		t.Errorf("buffer should be empty after Clear(), got %q", buf.Current())
	}

	// Adding a boundary after clear should not trigger callback (empty buffer)
	buf.Add(' ')

	// Give time for any goroutine to run
	time.Sleep(10 * time.Millisecond)

	if callCount != 0 {
		t.Errorf("callback should not be called for empty buffer, but was called %d times", callCount)
	}
}

func TestBufferBackspaceEmpty(t *testing.T) {
	buf := NewBuffer(nil)

	// Backspace on empty buffer should not panic
	buf.Backspace()
	buf.Backspace()
	buf.Backspace()

	if buf.Len() != 0 {
		t.Errorf("expected length 0, got %d", buf.Len())
	}
}

func TestBufferCyrillic(t *testing.T) {
	var capturedWord string
	var wg sync.WaitGroup
	wg.Add(1)

	buf := NewBuffer(func(word string) {
		capturedWord = word
		wg.Done()
	})

	// Type "привет " (Russian for "hello")
	for _, r := range "привет" {
		buf.Add(r)
	}
	buf.Add(' ')

	// Wait for callback
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if capturedWord != "привет" {
			t.Errorf("expected 'привет', got %q", capturedWord)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("callback not called within timeout")
	}
}

func TestBufferNilCallback(t *testing.T) {
	buf := NewBuffer(nil)

	// Should not panic with nil callback
	buf.Add('h')
	buf.Add('i')
	buf.Add(' ')

	// Give time for any goroutine to run
	time.Sleep(10 * time.Millisecond)
}
