package application

import (
	"time"

	"puzzle/scores"
)

// ScoreStore defines the personal-best persistence operations needed by the controller.
type ScoreStore interface {
	Get(imagePath, mode string, rows, cols int) (scores.Result, bool, error)
	Update(imagePath, mode string, rows, cols, moves int, elapsed time.Duration) (scores.Result, bool, error)
}
