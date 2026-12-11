package classifier

import "testing"

func TestSyntheticExamples(t *testing.T) {
	for text, want := range map[string]string{"паника тревога": "anxiety", "родители мама": "family", "травля унижают": "bullying", "неизвестно": "other", "": "other"} {
		if got := Category(text); got != want {
			t.Fatalf("category=%s want=%s", got, want)
		}
	}
	if !Crisis("Мне угрожают: меня убьют") || Crisis("Учебный нейтральный вопрос") {
		t.Fatal("crisis phrase matching failed")
	}
}
