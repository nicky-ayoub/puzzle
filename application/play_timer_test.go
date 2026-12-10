package application

import (
	"testing"
	"time"
)

func TestPlayTimerPauseResumeReset(t *testing.T) {
	var timer playTimer
	start := time.Unix(100, 0)
	timer.Start(start)
	if !timer.Started() {
		t.Fatal("timer did not start")
	}

	timer.Pause(start.Add(10 * time.Second))
	if got := timer.Elapsed(start.Add(20 * time.Second)); got != 10*time.Second {
		t.Fatalf("paused elapsed = %v, want 10s", got)
	}

	timer.Resume(start.Add(20 * time.Second))
	if got := timer.Elapsed(start.Add(25 * time.Second)); got != 15*time.Second {
		t.Fatalf("resumed elapsed = %v, want 15s", got)
	}

	timer.Reset()
	if timer.Started() {
		t.Fatal("reset timer remains started")
	}
	if got := timer.Elapsed(start.Add(30 * time.Second)); got != 0 {
		t.Fatalf("reset elapsed = %v, want 0", got)
	}
}
