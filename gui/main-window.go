package gui

import (
	"image/color"
	db "vocabulary/db"
	m "vocabulary/models"
	"vocabulary/settings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/rs/zerolog/log"
)

func mainWindowInit(a fyne.App) fyne.Window {
	w := a.NewWindow("English-In-Training")

	wordEntry := widget.NewEntry()
	wordEntry.SetText("Flame")

	translationEntry := widget.NewEntry()
	translationEntry.SetText("Пламя")

	wordLabel := createLabelWithBackground(widget.NewLabel(settings.Translations["wordLabel"]), color.NRGBA{R: 80, G: 80, B: 80, A: 105})
	translationLabel := createLabelWithBackground(widget.NewLabel(settings.Translations["translationLabel"]), color.NRGBA{R: 80, G: 80, B: 80, A: 105})

	wType := widget.NewSelect([]string{
		settings.Translations[m.Noun],
		settings.Translations[m.Adjective],
		settings.Translations[m.Verb],
		settings.Translations[m.Adverb],
		settings.Translations[m.Phrase],
	}, func(value string) {
		log.Debug().Msgf("Select set to %v", value)
	})

	submitButton := widget.NewButton(settings.Translations["submitButton"], func() {
		newWord := m.Word{
			Word:        setUpperAndLower(wordEntry.Text),
			Translation: translationEntry.Text,
			Type:        m.WordTypeIndexes[wType.SelectedIndex()],
			Confidence:  m.CLevelNew,
			Repetitions: 0,
			Mistakes:    0,
		}
		err := db.AddNewWord(newWord)
		if err != nil {
			log.Error().Msgf("Add new word error: %v", err)
		} else {
			log.Info().Msgf(
				"Form submitted.\nThe word: %v\nTranslation: %v\nWord Type: %v",
				wordEntry.Text,
				translationEntry.Text,
				m.WordTypeIndexes[wType.SelectedIndex()],
			)
		}
	})

	traningButton := widget.NewButton(settings.Translations["traningButton"], func() {
		tw, err := createTrainingWindow(w)
		if err != nil {
			if err != ErrNotEnoughWords {
				log.Info().Err(err)
			} else {
				log.Error().Err(err)
			}
			tw.Show()
		}
	})

	vocabularyButton := widget.NewButton(settings.Translations["vocabularyButton"], func() {
		vw := createVocabularyWindow(w)
		if vw != nil {
			vw.Show()
		}
	})

	formContent := container.New(
		layout.NewGridLayoutWithColumns(2),
		wordLabel, wordEntry,
		translationLabel, translationEntry,
		wType, submitButton,
	)

	form := container.New(
		layout.NewVBoxLayout(),
		formContent,
		widget.NewSeparator(),
		container.New(layout.NewHBoxLayout(), layout.NewSpacer(), vocabularyButton, layout.NewSpacer(), traningButton, layout.NewSpacer()),
	)

	rect := canvas.NewRectangle(color.NRGBA{R: 90, G: 20, B: 40, A: 255})
	rect.SetMinSize(fyne.NewSize(400, 250))

	formOnBackground := container.NewStack(
		rect,
		container.New(layout.NewCenterLayout(), form),
	)

	content := container.New(
		layout.NewCenterLayout(),
		formOnBackground,
	)

	w.SetContent(content)
	w.Resize(fyne.NewSize(600, 400))
	return w
}

func StartMainWindow(a fyne.App) {
	mainWindow := mainWindowInit(a)
	mainWindow.SetMaster()
	mainWindow.Show()
}
