package db

import (
	"errors"
	"fmt"
	m "vocabulary/models"

	_ "github.com/mattn/go-sqlite3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var gdb *gorm.DB
var ErrorWordIsExist = errors.New("the word is already exist")

func Init() error {
	var err error
	gdb, err = gorm.Open(sqlite.Open("words.db"), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("db open error: %v", err)
	}

	err = gdb.AutoMigrate(&m.Word{})
	if err != nil {
		return fmt.Errorf("auto migrate error: %v", err)
	}
	return nil
}

func Close() error {
	db, err := gdb.DB()
	if err != nil {
		return err
	}
	if err := db.Close(); err != nil {
		return err
	}
	return nil
}

func AddNewWord(w m.Word) error {
	if IsExist(w) {
		return ErrorWordIsExist
	}
	result := gdb.Create(&w)
	return result.Error
}

func IsExist(w m.Word) bool {
	var count int64
	gdb.Model(&m.Word{}).Where("word = ? AND type = ?", w.Word, w.Type).Count(&count)
	return count > 0
}

func GetRecordsCount() uint {
	var totalCount int64
	gdb.Model(&m.Word{}).Count(&totalCount)
	return uint(totalCount)
}

func GetNWords(n int) ([]m.Word, error) {
	var words []m.Word
	err := gdb.Order("RANDOM()").
		Limit(n).
		Find(&words).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get words: %w", err)
	}
	return words, nil
}
