package gui

import (
	"vocabulary/settings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
)

func createVocabularyWindow(mw fyne.Window) *dialog.CustomDialog {
	content := container.New(layout.NewCenterLayout())
	d := dialog.NewCustom("Vocabulary(in progress)", settings.Translations["dismiss"], content, mw)
	d.Resize(fyne.NewSize(600, 400))
	return d
}
