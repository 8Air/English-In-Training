package gui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func createLabelWithBackground(label *widget.Label, bgColor color.Color) *fyne.Container {
	bg := canvas.NewRectangle(bgColor)
	label.TextStyle.Bold = true

	return container.NewStack(bg, container.New(layout.NewCenterLayout(), label))
}

func setUpperAndLower(word string) string {
	firstChar := word[0]
	restOfString := word[1:]

	return strings.ToUpper(string(firstChar)) + strings.ToLower(restOfString)
}
