package models

type ConfidenceLevel uint

const (
	CLevelNew ConfidenceLevel = iota + 1
	CLevelLow
	CLevelIntermediate
	CLevelGood
	CLevelExcellent
	CLevelPerfect
)

type WordType string

const (
	Noun      = "noun"
	Adjective = "adjective"
	Verb      = "verb"
	Adverb    = "adverb"
	Phrase    = "phrase"
)

var WordTypeIndexes = map[int]WordType{
	0: Noun,
	1: Adjective,
	2: Verb,
	3: Adverb,
	4: Phrase,
}

type Word struct {
	ID          uint     `gorm:"primaryKey"`
	Word        string   `gorm:"size:100;not null"`
	Translation string   `gorm:"size:100;not null"`
	Type        WordType `gorm:"size:100;not null"`
	Confidence  ConfidenceLevel
	Repetitions uint
	Mistakes    uint
}
