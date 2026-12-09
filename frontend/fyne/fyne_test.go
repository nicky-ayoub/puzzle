package fyne

import "testing"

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
