package design

import (
	"strings"
	"testing"
)

func TestMessageField(t *testing.T) {
	value := strings.Repeat("Long message with Unicode 🌻\n", 2000) + "Last line"
	field := MessageField(t.Name(), value)
	if field.Text() != value || field.Caret() != 0 {
		t.Fatal("expected the complete text starting at line one")
	}
	field.SetCaret(7)
	if next := MessageField(t.Name(), value); next != field || next.Caret() != 7 {
		t.Error("redraw discarded the reader position")
	}
}
