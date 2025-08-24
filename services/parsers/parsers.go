package services

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type SourceType uint

const (
	KindleTxt SourceType = iota
	KindleDb
	XML
	JSON
	XLS
)

type Parser interface {
	Parse(filePath string) error
}

type FileParserRegistry struct {
	parsers map[SourceType]Parser
}

func RegistryParsers() *FileParserRegistry {
	registry := &FileParserRegistry{
		parsers: make(map[SourceType]Parser),
	}

	registry.parsers[KindleTxt] = &KindleOld{}

	return registry
}

/*
---Kindle Old list---
Kindle 7th-10th gen
Kindle 4, 5
Kindle Touch
Kindle Paperwhite 1-2
*/
type KindleOld struct{}

func (p *KindleOld) Parse(path string) error {
	file, err := os.Open(path)
	result := make(map[string]string)
	if err != nil {
		return err
	}

	defer file.Close()

	stringNumber := 1
	separatorString := 5
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		if stringNumber == 4 {
			s := scanner.Text()
			s = strings.TrimSuffix(strings.TrimPrefix(s, "“"), "”")
			fmt.Println(s)
			result[s] = ""
		}
		stringNumber++

		if stringNumber == separatorString {
			stringNumber = 0
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

/*
---Kindle New list---
Kindle Paperwhite 3
Kindle Voyage
Kindle Oasis
*/
type KindleNew struct{}

func (p *KindleNew) Parse(path string) error { return nil }

// JSON
type JSONParser struct{}

func (p *JSONParser) Parse(path string) error { return nil }

// XLS and XLSX tables
type XLSParser struct{}

func (p *XLSParser) Parse(path string) error { return nil }
