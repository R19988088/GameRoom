package app

import (
	"math"
	"sync"
	"time"
)

// A rewind is a row of checkpoints: the machine as it was at each moment the
// player asked for one. Nothing is captured by the clock — a MAME state is tens
// of megabytes and writing one stops the core for tens of milliseconds — so the
// row costs nothing while the game runs and grows only when the panel is open
// and the player presses "记一格". What is kept is bounded by bytes, so a heavy
// core holds a few checkpoints rather than a gigabyte.
const (
	rewindBytes      = 128 << 20
	rewindMaxEntries = 240
	rewindMaxState   = rewindBytes / 2
)

// rewindEntry is one captured state and the frame it was taken on.
type rewindEntry struct {
	Frame int
	Data  []byte
}

// checkpointMax is how many states of this size the byte budget keeps. A state
// over half the budget leaves room for one at most; the panel says so and still
// offers the save slots.
func checkpointMax(size int) int {
	if size <= 0 || size > rewindMaxState {
		return 0
	}
	max := int(rewindBytes / int64(size))
	if max < 1 {
		return 0
	}
	if max > rewindMaxEntries {
		max = rewindMaxEntries
	}
	return max
}

// rewind is the row the panel steps back through. The panel adds to it when the
// player asks for a checkpoint; the window's thread reads it while the panel is
// open, which is why it carries a lock of its own.
type rewind struct {
	mu      sync.Mutex
	step    int     // frames between captures, 0 when the core has no state
	max     int     // how many captures are kept
	fps     float64 // the machine's rate, for reading frames as milliseconds
	planned bool
	last    int // the frame of the newest capture, -1 for none
	idx     int // the entry the picture is at, -1 for the live edge
	frozen  bool
	note    string
	// noState is a core that has no save state at all. A core whose state is
	// merely too big or too slow to keep a row is still savable: the panel's
	// slots work, only the timeline is left out.
	noState bool
	entries []rewindEntry
	cost    time.Duration
}

// reset empties the row and forgets the plan: a new game plans it again.
func (r *rewind) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.step, r.max, r.planned = 0, 0, false
	r.last, r.idx = -1, -1
	r.frozen = false
	r.entries = nil
	r.note = ""
	r.noState = false
	r.cost = 0
	r.fps = 0
}

// ms is the game's time for a number of its frames, as the timeline reads it.
func (r *rewind) ms(frames int) int {
	fps := r.fps
	if fps <= 0 {
		fps = 60
	}
	return int(math.Round(float64(frames) * 1000 / fps))
}

// freeze stops the row from growing while the panel is open, so the states it
// shows are the ones the game really had and not a row that moves under the
// pointer.
func (r *rewind) freeze(on bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.frozen = on
	r.idx = -1
}

// trim drops the oldest captures until the row fits the plan.
func (r *rewind) trim() {
	for len(r.entries) > r.max && len(r.entries) > 0 {
		r.entries = r.entries[1:]
		if r.idx > 0 {
			r.idx--
		}
	}
}

// add puts one state at the end of the row.
func (r *rewind) add(frame int, data []byte) {
	r.entries = append(r.entries, rewindEntry{Frame: frame, Data: data})
	r.trim()
}

// view is what the panel draws: how many states there are, which one the picture
// is at, how far back that is in milliseconds of play, and whether the row is live.
type rewindView struct {
	Count int
	Idx   int
	Back  int // milliseconds behind the live edge, 0 while live
	Span  int // milliseconds the whole row covers
	Seg   int // milliseconds of game in one step of the timeline
	Step  int // frames of game in one segment
	Note  string
}

func (r *rewind) view() rewindView {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := rewindView{Count: len(r.entries), Idx: r.idx, Step: r.step, Note: r.note}
	if r.step > 0 {
		v.Seg = r.ms(r.step)
	}
	if len(r.entries) > 0 {
		if r.idx >= 0 && r.idx < len(r.entries) {
			v.Back = r.ms(r.entries[len(r.entries)-1].Frame - r.entries[r.idx].Frame)
		}
		// The row is counted in whole segments: twenty of them are two seconds of
		// play, even though the oldest and the newest are nineteen apart.
		if r.step > 0 {
			v.Span = r.ms(len(r.entries) * r.step)
		} else if len(r.entries) > 1 {
			v.Span = r.ms(r.entries[len(r.entries)-1].Frame - r.entries[0].Frame)
		}
	}
	return v
}

// jump answers the state at i and makes the picture sit there.
func (r *rewind) jump(i int) (rewindEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if i < 0 || i >= len(r.entries) {
		return rewindEntry{}, false
	}
	r.idx = i
	return r.entries[i], true
}

// back is one step towards the past: from the live edge it goes to the newest
// capture, and from there one capture further each time.
func (r *rewind) back() (rewindEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.entries) == 0 {
		return rewindEntry{}, false
	}
	switch {
	case r.idx < 0:
		r.idx = len(r.entries) - 1
	case r.idx > 0:
		r.idx--
	}
	return r.entries[r.idx], true
}

// forward is one step back towards the live edge.
func (r *rewind) forward() (rewindEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.idx < 0 || len(r.entries) == 0 {
		return rewindEntry{}, false
	}
	if r.idx < len(r.entries)-1 {
		r.idx++
	}
	return r.entries[r.idx], true
}

// captureCheckpoint files the machine as it is now. It runs only when the panel
// is open and the player asks for a point — the core is paused there, so the
// state write costs the player nothing. No clock drives it: a MAME state is tens
// of megabytes, and writing one every few frames is what made the heavy cores
// stutter.
func (a *App) captureCheckpoint() {
	s := a.core
	if s == nil {
		return
	}
	r := &a.rew
	if !s.CanState() {
		r.mu.Lock()
		r.note = "这个核心不能存档"
		r.mu.Unlock()
		return
	}
	frame := s.Frames()
	r.mu.Lock()
	for _, e := range r.entries {
		if e.Frame == frame {
			r.mu.Unlock()
			return
		}
	}
	r.mu.Unlock()

	start := time.Now()
	data, err := s.SaveState()
	cost := time.Since(start)

	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		r.note = err.Error()
		return
	}
	max := checkpointMax(len(data))
	if max == 0 {
		r.note = "这个核心一份存档太大，检查点没有开；存档面板照旧可用"
		return
	}
	r.planned, r.step, r.fps, r.max = true, 0, s.FPS(), max
	r.cost = cost
	r.last = frame
	r.note = ""
	if max == 1 {
		r.note = "只保留 1 个检查点：一份存档接近上限"
	}
	r.add(frame, data)
}

// rewindTo puts the game at the entry i of the row: the state goes back in, and
// one frame is let through so the glass shows it.
func (a *App) rewindTo(i int) {
	if a.core == nil {
		return
	}
	e, ok := a.rew.jump(i)
	if !ok {
		return
	}
	if err := a.core.LoadState(e.Data); err != nil {
		a.rew.mu.Lock()
		a.rew.note = err.Error()
		a.rew.mu.Unlock()
		return
	}
	a.core.Step()
}
