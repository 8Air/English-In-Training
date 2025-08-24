package gui

import (
	"errors"
	"fmt"
	"image/color"
	db "vocabulary/db"
	m "vocabulary/models"
	"vocabulary/settings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

var ErrNotEnoughWords = errors.New("there are no enough words in the vocabulary")
var trainingLabels = make(map[string]*widget.Label)

func createTrainingWindow(mw fyne.Window) (*dialog.CustomDialog, error) {
	title := "Training"
	records := db.GetRecordsCount()
	var minWords uint = 4

	if db.GetRecordsCount() < minWords {
		title = title + fmt.Sprintf("\nYou have only %d word(s). Add %d more to practice", records, minWords-records)
		d := dialog.NewCustom(title, settings.Translations["dismiss"], container.New(layout.NewCenterLayout()), mw)
		d.Resize(fyne.NewSize(600, 400))
		return d, nil
	}

	var trainingWordCount uint = 10
	var err error
	if records <= trainingWordCount {
		trainingWordCount = records
		err = ErrNotEnoughWords
	}

	words, err2 := db.GetNWords(int(records))
	if err2 != nil {
		return nil, err2
	}

	content := initCard(words)

	d := dialog.NewCustom(title, settings.Translations["dismiss"], content, mw)
	d.Resize(fyne.NewSize(600, 400))
	return d, err
}

func initCard(w []m.Word) *fyne.Container {
	rect := canvas.NewRectangle(color.NRGBA{R: 90, G: 20, B: 40, A: 255})
	rect.SetMinSize(fyne.NewSize(400, 250))
	counter := 0
	l := len(w)

	nextButton := widget.NewButton(settings.Translations["nextButton"], func() {
		if counter < l {
			updateCard(w[counter], counter+1, l)
			counter++
		}
	})

	desColor := color.NRGBA{R: 80, G: 80, B: 80, A: 105}
	resColor := color.NRGBA{R: 50, G: 50, B: 50, A: 205}

	descriptionWordLabel := createLabelWithBackground(widget.NewLabel(settings.Translations["wordLabel"]), desColor)
	descriptionTranslationLabel := createLabelWithBackground(widget.NewLabel(settings.Translations["translationLabel"]), desColor)
	descriptionTypeLabel := createLabelWithBackground(widget.NewLabel(settings.Translations["wordTypeLabel"]), desColor)

	trainingLabels["wordLabel"] = widget.NewLabel("")
	trainingLabels["translationLabel"] = widget.NewLabel("")
	trainingLabels["typeLabel"] = widget.NewLabel("")
	trainingLabels["remaning"] = widget.NewLabel("")

	wordLabel := createLabelWithBackground(trainingLabels["wordLabel"], resColor)
	translationLabel := createLabelWithBackground(trainingLabels["translationLabel"], resColor)
	typeLabel := createLabelWithBackground(trainingLabels["typeLabel"], resColor)

	cardContent := container.New(
		layout.NewGridLayoutWithColumns(2),
		descriptionWordLabel, wordLabel,
		descriptionTranslationLabel, translationLabel,
		descriptionTypeLabel, typeLabel,
		trainingLabels["remaning"], nextButton,
	)

	card := container.New(
		layout.NewVBoxLayout(),
		cardContent,
	)

	cardOnBackground := container.NewStack(
		rect,
		container.New(layout.NewCenterLayout(), card),
	)

	updateCard(w[counter], counter+1, l)
	counter++

	return container.New(
		layout.NewCenterLayout(),
		cardOnBackground,
	)
}

func updateCard(w m.Word, counter, all int) {
	trainingLabels["wordLabel"].Text = w.Word
	trainingLabels["translationLabel"].Text = w.Translation
	trainingLabels["typeLabel"].Text = settings.Translations[string(w.Type)]
	trainingLabels["remaning"].Text = fmt.Sprintf("%d/%d", counter, all)

	for _, label := range trainingLabels {
		label.Refresh()
	}
}
