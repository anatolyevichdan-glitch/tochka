// Учебный наивный байесовский классификатор на синтетических примерах.
package classifier

import (
	"math"
	"strings"
	"unicode"
)

// These synthetic examples form a coursework baseline, not a clinical model.
// Слова распределены по заранее заданным категориям.
var examples = map[string]string{
	"anxiety":  "тревога тревожно страх паника стресс беспокойство бессонница переживаю волнуюсь",
	"conflict": "конфликт ссора поссорились спор ругаемся одногруппники коллеги обида",
	"bullying": "буллинг травля издеваются унижают обзывают преследуют насмешки",
	"family":   "семья родители мама папа дома развод родственники супруг отношения",
	"safety":   "угроза опасность насилие избивают убьют суицид самоубийство",
	"other":    "вопрос помощь совет ситуация поддержка консультация",
}

func tokens(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
}

func Category(text string) string {
	words := tokens(text)
	if len(words) == 0 {
		return "other"
	}
	// Подготавливаем частоты слов, словарь и размеры примеров.
	counts := map[string]map[string]int{}
	vocab := map[string]bool{}
	totals := map[string]int{}
	for category, sample := range examples {
		counts[category] = map[string]int{}
		for _, word := range tokens(sample) {
			counts[category][word]++
			totals[category]++
			vocab[word] = true
		}
	}
	best := "other"
	score := math.Inf(-1)
	matched := false
	// Fixed order makes ties deterministic.
	for _, category := range []string{"other", "anxiety", "conflict", "bullying", "family", "safety"} {
		value := 0.0
		for _, word := range words {
			if !vocab[word] {
				continue
			}
			matched = true
			// Суммируем логарифмы вероятностей слов со сглаживанием.
			value += math.Log(float64(counts[category][word]+1) / float64(totals[category]+len(vocab)))
		}
		if value > score {
			score = value
			best = category
		}
	}
	if !matched {
		return "other"
	}
	return best
}

// Отдельная проверка кризисных фраз, не зависящая от оценки категории.
func Crisis(text string) bool {
	text = strings.ToLower(text)
	for _, phrase := range []string{"суицид", "самоубий", "убить себя", "покончить с собой", "меня убьют", "угроза жизни", "избивают"} {
		if strings.Contains(text, phrase) {
			return true
		}
	}
	return false
}
