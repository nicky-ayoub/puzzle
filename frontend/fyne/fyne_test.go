package fyne

import (
	"strings"
	"testing"
	"time"

	"puzzle/application"
)

func TestTileAtDestination(t *testing.T) {
	tests := []struct {
		name       string
		value      int
		row        int
		col        int
		cols       int
		wantAtDest bool
	}{
		{name: "top left", value: 1, row: 0, col: 0, cols: 4, wantAtDest: true},
		{name: "middle", value: 6, row: 1, col: 1, cols: 4, wantAtDest: true},
		{name: "bottom right", value: 12, row: 2, col: 3, cols: 4, wantAtDest: true},
		{name: "wrong column", value: 6, row: 1, col: 0, cols: 4},
		{name: "wrong row", value: 6, row: 0, col: 1, cols: 4},
		{name: "empty tile", value: 0, row: 0, col: 0, cols: 4},
		{name: "invalid column count", value: 1, row: 0, col: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := tileAtDestination(test.value, test.row, test.col, test.cols); got != test.wantAtDest {
				t.Errorf("tileAtDestination(%d, %d, %d, %d) = %t, want %t",
					test.value, test.row, test.col, test.cols, got, test.wantAtDest)
			}
		})
	}
}

func TestReferencePreviewButtonLabel(t *testing.T) {
	if got := referencePreviewButtonLabel(false); got != "Reference preview" {
		t.Fatalf("hidden preview label = %q, want Reference preview", got)
	}
	if got := referencePreviewButtonLabel(true); got != "Hide preview" {
		t.Fatalf("visible preview label = %q, want Hide preview", got)
	}
}

func TestAboutMessageIncludesReleaseAndCopyrightDetails(t *testing.T) {
	message := aboutMessage()
	for _, want := range []string{
		"Puzzle",
		"Version: " + appVersion,
		"Release date: " + releaseDate,
		"Author: Nicky Ayoub",
		"Copyright (c) " + copyrightYear + " Nicky Ayoub",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("aboutMessage() = %q, want it to contain %q", message, want)
		}
	}
}

func TestStatsTextIncludesClassicSelectionPrompt(t *testing.T) {
	state := application.State{
		MoveCount:       3,
		Elapsed:         65 * time.Second,
		SelectionPrompt: "Select another tile to swap",
	}

	got := statsText(state)
	if !strings.Contains(got, "Moves: 3") ||
		!strings.Contains(got, "Time: 01:05") ||
		!strings.Contains(got, "Time: 01:05  Select another tile to swap") {
		t.Fatalf("statsText() = %q, want moves, time, and selection prompt", got)
	}
	if strings.Contains(got, "\nSelect another tile to swap") {
		t.Fatalf("statsText() = %q, selection prompt should share the time line", got)
	}
}

func TestStatsTextIncludesPersonalBest(t *testing.T) {
	state := application.State{
		Phase:          application.PhaseWon,
		MoveCount:      12,
		Elapsed:        80 * time.Second,
		BestMoveCount:  12,
		BestElapsed:    75 * time.Second,
		IsPersonalBest: true,
	}

	got := statsText(state)
	if !strings.Contains(got, "Best: 12 moves / 01:15") {
		t.Fatalf("statsText() = %q, want personal-best stats", got)
	}
	if strings.Contains(got, "New personal best") {
		t.Fatalf("statsText() = %q, personal-best notice should not change the status height", got)
	}

	if got := winBannerText(state); got != "Puzzle solved!\nNew personal best" {
		t.Fatalf("winBannerText() = %q, want solved and personal-best messages", got)
	}
	state.IsPersonalBest = false
	if got := winBannerText(state); got != "Puzzle solved!" {
		t.Fatalf("winBannerText() = %q, want solved message only", got)
	}
}

func TestStatsTextIncludesPersistenceError(t *testing.T) {
	state := application.State{
		PersistenceError: "personal best save failed: disk full",
	}

	ui := &UI{}
	got := ui.statusText(state)
	if !strings.Contains(got, "Scores: personal best save failed: disk full") {
		t.Fatalf("statusText() = %q, want persistence error", got)
	}
}
