package appeals

import (
	"strings"
	"testing"
)

func TestMessageValidation(t *testing.T) {
	for _, text := range []string{"я", "Первая строка\nВторая строка", strings.Repeat("я", 2500)} {
		input := MessageInput{Text: "  " + text + "  "}
		if err := input.Validate(); err != nil || input.Text != text {
			t.Fatal("valid message was changed or rejected")
		}
	}
	for _, text := range []string{"", " \n ", strings.Repeat("я", 2501), "Текст\x00", "Текст\xff"} {
		input := MessageInput{Text: text}
		if input.Validate() == nil {
			t.Fatal("invalid message accepted")
		}
	}
}
