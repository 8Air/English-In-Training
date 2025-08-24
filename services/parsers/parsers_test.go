package services

import "testing"

func TestParse(t *testing.T) {
	parsers := RegistryParsers().parsers

	ko := parsers[KindleTxt]
	if err := ko.Parse("My Clippings.txt"); err != nil {
		t.Fatal(err)
	}
}
