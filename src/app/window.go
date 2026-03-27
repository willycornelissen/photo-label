package app

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"photo-viewer/src/loader"
)

// RunViewer initializes the GUI and displays the image at the given path.
func RunViewer(path string) {
	myApp := NewApp()
	myWindow := myApp.NewWindow("Photo Viewer")

	if path == "" {
		label := canvas.NewText("No image selected", nil)
		label.Alignment = fyne.TextAlignCenter
		myWindow.SetContent(container.NewCenter(label))
	} else {
		img, _, err := loader.LoadImage(path)
		if err != nil {
			// Show error in window instead of just exiting
			label := canvas.NewText(fmt.Sprintf("Failed to load image: %v", err), nil)
			label.Color = color.RGBA{R: 255, G: 0, B: 0, A: 255}
			myWindow.SetContent(container.NewCenter(label))
		} else {
			imageWidget := canvas.NewImageFromImage(img)
			imageWidget.FillMode = canvas.ImageFillContain
			myWindow.SetContent(container.NewMax(imageWidget))
		}
	}

	myWindow.SetMaster()
	myWindow.Resize(fyne.NewSize(800, 600))
	myWindow.SetFixedSize(false) // Allow resizing
	myWindow.ShowAndRun()
}
