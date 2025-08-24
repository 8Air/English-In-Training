package settings

import "testing"

func TestParseTranslations(t *testing.T) {
	SetLanguage(RussianLanguage)
	if Translations["wordLabel"] != "Слово" {
		t.Errorf("Element = %v\nTranslation = %v", "wordLabel", Translations["wordLabel"])
	}

	SetLanguage(EnglishLanguage)
	if Translations["wordLabel"] != "Word" {
		t.Errorf("Element = %v\nTranslation = %v", "wordLabel", Translations["wordLabel"])
	}

	SetLanguage(FranchLanguage)
	if Translations["wordLabel"] != "Word" {
		t.Errorf("Element = %v\nTranslation = %v", "wordLabel", Translations["wordLabel"])
	}
}
