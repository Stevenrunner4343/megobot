package parser

import (
	"testing"
)

func TestCleanMessages(t *testing.T) {
	input := "<p>привет мир! ссылка новости https://example.com/news</p>"
	expected := "привет мир! ссылка новости "

	result := cleanMessages(input)
	if result != expected {
		t.Errorf("получили %q, ожидали %q", result, expected)
	}

}
