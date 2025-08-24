package main

import (
	"os"
	"vocabulary/db"
	gui "vocabulary/gui"
	"vocabulary/settings"

	"fyne.io/fyne/v2/app"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	err := settings.SetLanguage(settings.RussianLanguage)
	if err != nil {
		if err != settings.ErrLangKeyNotExist {
			log.Warn().Msgf("Change laguage error: %v", err)
		} else {
			log.Err(err)
		}
	}
	mLog := zerolog.
		New(os.Stdout).
		Level(zerolog.DebugLevel).
		With().
		Timestamp().
		Logger()

	mLog.Info().Msgf("Application start. Interface language = %v", settings.AppLanguage)

	err = db.Init()
	if err != nil {
		mLog.Fatal().Msgf("Data base launch error: %v", err)
	}
	mLog.Info().Msg("Data Base initialization completed successfully!")
	defer db.Close()

	a := app.New()
	gui.StartMainWindow(a)
	a.Run()
}
