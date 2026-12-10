package application

import "time"

type playTimer struct {
	startedAt   time.Time
	accumulated time.Duration
	started     bool
	running     bool
}

func (t *playTimer) Start(now time.Time) {
	if t.started {
		return
	}
	t.started = true
	t.running = true
	t.startedAt = now
}

func (t *playTimer) Pause(now time.Time) {
	if !t.running {
		return
	}
	t.accumulated += now.Sub(t.startedAt)
	t.running = false
}

func (t *playTimer) Resume(now time.Time) {
	if !t.started || t.running {
		return
	}
	t.startedAt = now
	t.running = true
}

func (t *playTimer) Elapsed(now time.Time) time.Duration {
	if t.running {
		return t.accumulated + now.Sub(t.startedAt)
	}
	return t.accumulated
}

func (t *playTimer) Started() bool {
	return t.started
}

func (t *playTimer) Reset() {
	t.startedAt = time.Time{}
	t.accumulated = 0
	t.started = false
	t.running = false
}
