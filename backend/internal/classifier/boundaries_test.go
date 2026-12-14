package classifier

import "testing"

func TestCategoryNormalization(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"КОНФЛИКТ! Ссора, спор.", "conflict"},
		{"УГРОЗА опасность насилие", "safety"},
		{"Совет, поддержка, консультация", "other"},
		{"\nПАНИКА\tТРЕВОГА!", "anxiety"},
		{"12345 !!! \n", "other"},
	} {
		t.Run(tc.text, func(t *testing.T) {
			if got := Category(tc.text); got != tc.want {
				t.Errorf("Category(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}

func TestCrisisPhrases(t *testing.T) {
	for _, phrase := range []string{"СУИЦИД", "самоубийство", "хочу убить себя", "покончить с собой", "меня убьют", "угроза жизни", "меня избивают"} {
		t.Run(phrase, func(t *testing.T) {
			if !Crisis(phrase) {
				t.Error("crisis phrase not detected")
			}
		})
	}
	for _, text := range []string{"", "123", "Нужен совет по учебе"} {
		if Crisis(text) {
			t.Errorf("neutral text flagged: %q", text)
		}
	}
}
