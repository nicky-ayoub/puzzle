package fyne

import (
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func aboutMessage() string {
	return fmt.Sprintf(
		"%s\nVersion: %s\nRelease date: %s\nAuthor: Nicky Ayoub\nCopyright (c) %s Nicky Ayoub",
		appName, appVersion, releaseDate, copyrightYear,
	)
}

func (u *UI) showAbout() {
	var popup *widget.PopUp
	content := container.NewVBox(
		widget.NewLabelWithStyle("About "+appName, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel(aboutMessage()),
		widget.NewButton("Close", func() {
			popup.Hide()
		}),
	)
	popup = widget.NewModalPopUp(container.NewPadded(content), u.window.Canvas())
	popup.Show()
}

func (u *UI) withOverlay(background, panel fyne.CanvasObject) fyne.CanvasObject {
	dim := canvas.NewRectangle(colorDim)
	return container.NewStack(background, dim, container.NewCenter(container.NewPadded(panel)))
}

func (u *UI) pauseMenu() fyne.CanvasObject {
	presetButton := func(label string, size int) fyne.CanvasObject {
		return widget.NewButton(label, func() {
			u.runAction(func() error { return u.setDifficulty(size) })
		})
	}

	return container.NewVBox(
		widget.NewLabelWithStyle("Paused", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewButton("Resume", u.resumeGame),
		widget.NewButton("Restart", func() { u.runAction(u.replayImage) }),
		widget.NewButton("Choose image", u.openImagePicker),
		widget.NewButton("Quit", u.app.Quit),
		widget.NewSeparator(),
		widget.NewLabelWithStyle("Difficulty", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewGridWithColumns(2,
			presetButton("Easy (3x3)", 3),
			presetButton("Normal (4x4)", 4),
			presetButton("Hard (5x5)", 5),
			presetButton("Expert (6x6)", 6),
		),
	)
}

func (u *UI) imagePicker(initial bool) fyne.CanvasObject {
	images := u.Controller.Images()
	list := widget.NewList(
		func() int { return len(images) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, object fyne.CanvasObject) {
			object.(*widget.Label).SetText(filepath.Base(images[id]))
		},
	)
	u.imageList = list
	list.OnSelected = func(id widget.ListItemID) {
		if u.suppressImageSelection {
			return
		}
		if initial {
			u.imageChoice = int(id)
			return
		}
		u.runAction(func() error { return u.selectImage(int(id)) })
	}
	if u.imageChoice >= 0 && u.imageChoice < len(images) {
		u.suppressImageSelection = true
		list.Select(widget.ListItemID(u.imageChoice))
		u.suppressImageSelection = false
	}

	title := "Choose an image"
	actionLabel := "Back"
	action := u.closeImagePicker
	if initial {
		title = "Choose your first puzzle"
		actionLabel = "Start puzzle"
		action = func() {
			if u.imageChoice >= 0 {
				u.runAction(func() error { return u.selectImage(u.imageChoice) })
			}
		}
	}

	return container.NewVBox(
		widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewGridWrap(fyne.NewSize(520, 360), list),
		widget.NewButton(actionLabel, action),
	)
}
