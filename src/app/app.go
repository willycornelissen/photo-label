package app

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

// NewApp creates and initializes a new Fyne application instance.
func NewApp() fyne.App {
	a := app.New()
	return a
}
