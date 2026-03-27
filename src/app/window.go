package app

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"photo-viewer/src/errors"
	"photo-viewer/src/gemini"
	"photo-viewer/src/loader"
)

// transparentTheme overrides the button colors to be transparent.
type transparentTheme struct {
	fyne.Theme
}

func (t *transparentTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameButton || name == theme.ColorNameDisabledButton ||
		name == theme.ColorNameHover || name == theme.ColorNamePressed {
		return color.Transparent
	}
	return t.Theme.Color(name, variant)
}

// Global reference to the current app and label window
var currentApp fyne.App
var labelWindow fyne.Window

// RunViewer initializes the GUI and displays the image at the given path.
func RunViewer(path string) {
	currentApp = NewApp()
	myWindow := currentApp.NewWindow("Photo Viewer")

	if path == "" {
		label := canvas.NewText("No image selected", nil)
		label.Alignment = fyne.TextAlignCenter
		myWindow.SetContent(container.NewCenter(label))
	} else {
		img, _, err := loader.LoadImage(path)
		if err != nil {
			label := canvas.NewText(fmt.Sprintf("Failed to load image: %v", err), nil)
			label.Color = color.RGBA{R: 255, G: 0, B: 0, A: 255}
			myWindow.SetContent(container.NewCenter(label))
		} else {
			imageWidget := canvas.NewImageFromImage(img)
			imageWidget.FillMode = canvas.ImageFillContain

			labelStore := loader.NewFileLabelStore()

			// Create the info button with a transparent theme
			infoBtn := widget.NewButtonWithIcon("", theme.InfoIcon(), func() {
				showLabelWindow(path, labelStore)
			})
			infoBtnWithTheme := container.NewThemeOverride(infoBtn, &transparentTheme{theme.DefaultTheme()})

			// Position the button in the bottom right corner
			buttonOverlay := container.NewVBox(
				layout.NewSpacer(),
				container.NewHBox(layout.NewSpacer(), infoBtnWithTheme),
			)

			content := container.NewStack(imageWidget, buttonOverlay)
			myWindow.SetContent(content)
		}
	}

	myWindow.SetMaster()
	myWindow.Resize(fyne.NewSize(800, 600))
	myWindow.SetFixedSize(false)
	myWindow.ShowAndRun()
}

func showLabelWindow(photoPath string, store loader.LabelStore) {
	if labelWindow != nil {
		labelWindow.Close()
	}

	labelWindow = currentApp.NewWindow("Photo Label")
	
	exists, err := store.CheckLabel(photoPath)
	if err != nil {
		errors.Log("FS Error checking label: %v", err)
		dialog.ShowError(err, labelWindow)
		return
	}

	if exists {
		content, err := store.LoadLabel(photoPath)
		if err != nil {
			errors.Log("FS Error loading label: %v", err)
			dialog.ShowError(err, labelWindow)
			return
		}

		md := widget.NewRichTextFromMarkdown(content)
		md.Wrapping = fyne.TextWrapWord
		
		scroll := container.NewScroll(md)
		labelWindow.SetContent(container.NewPadded(scroll))
	} else {
		msg := widget.NewLabel("No local label found for this photo.")
		fetchBtn := widget.NewButtonWithIcon("Load from Internet", theme.DownloadIcon(), func() {
			fetchAndSaveLabel(photoPath, store)
		})
		
		content := container.NewCenter(container.NewVBox(msg, fetchBtn))
		labelWindow.SetContent(container.NewPadded(content))
	}

	labelWindow.Resize(fyne.NewSize(400, 300))
	labelWindow.Show()
}

func fetchAndSaveLabel(photoPath string, store loader.LabelStore) {
	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		err := fmt.Errorf("GOOGLE_API_KEY environment variable is not set")
		errors.Log("API Error: %v", err)
		dialog.ShowError(err, labelWindow)
		return
	}

	errors.Log("Starting label fetch for: %s", photoPath)
	// Show loading indicator
	prog := dialog.NewProgressInfinite("Fetching Label", "Asking Gemini to describe the image...", labelWindow)
	prog.Show()

	go func() {
		defer func() {
			fyne.Do(func() {
				prog.Hide()
			})
		}()

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		client, err := gemini.NewGoogleGeminiClient(ctx, apiKey)
		if err != nil {
			errors.Log("API Client Error: %v", err)
			fyne.Do(func() {
				dialog.ShowError(fmt.Errorf("failed to create Gemini client: %v", err), labelWindow)
			})
			return
		}

		// Load image bytes
		imgBytes, err := os.ReadFile(photoPath)
		if err != nil {
			errors.Log("FS Read Error: %v", err)
			fyne.Do(func() {
				dialog.ShowError(fmt.Errorf("failed to read photo file: %v", err), labelWindow)
			})
			return
		}

		// Determine MIME type
		mimeType := "image/jpeg"
		if strings.HasSuffix(strings.ToLower(photoPath), ".png") {
			mimeType = "image/png"
		} else if strings.HasSuffix(strings.ToLower(photoPath), ".webp") {
			mimeType = "image/webp"
		}

		description, err := client.DescribeImage(ctx, imgBytes, mimeType)
		if err != nil {
			errors.Log("API Fetch Error: %v", err)
			fyne.Do(func() {
				dialog.ShowError(fmt.Errorf("failed to fetch description: %v", err), labelWindow)
			})
			return
		}

		err = store.SaveLabel(photoPath, description)
		if err != nil {
			errors.Log("FS Save Error: %v", err)
			fyne.Do(func() {
				dialog.ShowError(fmt.Errorf("failed to save label file: %v", err), labelWindow)
			})
			return
		}

		errors.Log("Label successfully saved for: %s", photoPath)
		fyne.Do(func() {
			dialog.ShowInformation("Success", "Label fetched and saved successfully.", labelWindow)
			// Refresh the window to show the new content
			showLabelWindow(photoPath, store)
		})
	}()
}
