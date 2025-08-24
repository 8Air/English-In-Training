package settings

import (
	"encoding/json"
	"errors"
	"os"
)

type Language string

const (
	RussianLanguage Language = "russian"
	EnglishLanguage Language = "english"
	FranchLanguage  Language = "franch"
)

var AppLanguage Language

var Translations map[string]string

var ErrLangKeyNotExist = errors.New("lang key doesn't exist. Lang set to english")

func SetLanguage(l Language) error {
	AppLanguage = l
	if err := ParseTranslations(); err != nil {
		return err
	}
	return nil
}

func ParseTranslations() error {
	data, err := os.ReadFile("settings/lang.json")
	if err != nil {
		return err
	}

	var allTexts map[Language]map[string]string
	if err := json.Unmarshal(data, &allTexts); err != nil {
		return err
	}

	if languageTexts, exists := allTexts[AppLanguage]; exists {
		Translations = languageTexts
	} else {
		Translations = allTexts["english"]
		return ErrLangKeyNotExist
	}
	return nil
}
