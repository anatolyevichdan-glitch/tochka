package appeals

import (
	"errors"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	for _, category := range []string{"anxiety", "conflict", "bullying", "family", "safety", "other"} {
		input := Input{Category: category, Description: "  Учебное обращение  "}
		if err := input.Validate(); err != nil || input.Description != "Учебное обращение" {
			t.Fatalf("category %s: %v", category, err)
		}
	}
	for _, length := range []int{10, 2500} {
		input := Input{Category: "anxiety", Description: strings.Repeat("я", length)}
		if err := input.Validate(); err != nil {
			t.Fatalf("valid length %d rejected", length)
		}
	}
	for _, input := range []Input{
		{Category: "unknown", Description: "Учебное обращение"},
		{Category: "safety", Description: "         "},
		{Category: "anxiety", Description: strings.Repeat("я", 9)},
		{Category: "anxiety", Description: strings.Repeat("я", 2501)},
		{Category: "anxiety", Description: "Учебный\u0000 пример"},
		{Category: "anxiety", Description: "\xffУчебный пример"},
	} {
		if !errors.Is(input.Validate(), ErrInvalid) {
			t.Fatal("invalid appeal accepted")
		}
	}
}
