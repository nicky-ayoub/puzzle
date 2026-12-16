package fyne

import (
	"fmt"
	"time"

	"puzzle/application"
)

func referencePreviewButtonLabel(showing bool) string {
	if showing {
		return "Hide preview"
	}
	return "Reference preview"
}

func statsText(state application.State) string {
	totalSeconds := int(state.Elapsed / time.Second)
	text := fmt.Sprintf("Moves: %d\nTime: %02d:%02d", state.MoveCount, totalSeconds/60, totalSeconds%60)
	if state.SelectionPrompt != "" {
		text += "  " + state.SelectionPrompt
	}
	if state.BestMoveCount > 0 {
		bestSeconds := int(state.BestElapsed / time.Second)
		text += fmt.Sprintf("\nBest: %d moves / %02d:%02d",
			state.BestMoveCount, bestSeconds/60, bestSeconds%60)
	}
	return text
}

func winBannerText(state application.State) string {
	text := "Puzzle solved!"
	if state.IsPersonalBest {
		text += "\nNew personal best"
	}
	return text
}

func (u *UI) statusText(state application.State) string {
	text := statsText(state)
	if u.statusMessage != "" {
		text += "\nError: " + u.statusMessage
	}
	if state.PersistenceError != "" {
		text += "\nScores: " + state.PersistenceError
	}
	return text
}

func (u *UI) refreshStats(state application.State) {
	if u.statsLabel == nil {
		return
	}
	text := u.statusText(state)
	if u.statsLabel.Text != text {
		u.statsLabel.SetText(text)
	}
}
