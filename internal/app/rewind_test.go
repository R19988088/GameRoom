package app

import "testing"

// TestCheckpointMax: the row is sized by bytes alone now that nothing is
// captured on a clock. A state over half the budget leaves no row; a heavy one
// holds a few checkpoints; the cap keeps the rest at 240.
func TestCheckpointMax(t *testing.T) {
	if got := checkpointMax(22037); got != 240 {
		t.Fatalf("a small state holds %d checkpoints, want the 240 cap", got)
	}
	if got := checkpointMax(16 << 20); got != 8 {
		t.Fatalf("a 16MB state holds %d checkpoints, want 8", got)
	}
	if got := checkpointMax(50 << 20); got != 2 {
		t.Fatalf("a 50MB state holds %d checkpoints, want 2", got)
	}
	if got := checkpointMax(107 << 20); got != 0 {
		t.Fatalf("a 107MB state holds %d checkpoints, want none", got)
	}
	if got := checkpointMax(0); got != 0 {
		t.Fatalf("a core with no state holds %d checkpoints, want none", got)
	}
}

// TestRewindRowStepsBackThroughTheCheckpoints: the row keeps the newest manual
// points, reads the span between first and last in the game's time, and steps
// back one point at a time.
func TestRewindRowStepsBackThroughTheCheckpoints(t *testing.T) {
	var r rewind
	r.reset()
	r.mu.Lock()
	r.max, r.planned, r.step, r.fps = 3, true, 0, 60
	r.mu.Unlock()
	for i := 1; i <= 3; i++ {
		r.mu.Lock()
		r.add(i*60, []byte{byte(i)})
		r.mu.Unlock()
	}
	v := r.view()
	if v.Count != 3 {
		t.Fatalf("the row keeps %d checkpoints, want 3", v.Count)
	}
	if v.Seg != 0 {
		t.Fatalf("a manual row reads %d ms per step, want 0", v.Seg)
	}
	if v.Span != 2000 {
		t.Fatalf("the row covers %d ms, want 2000", v.Span)
	}
	if v.Idx != -1 || v.Back != 0 {
		t.Fatalf("at the live edge idx is %d and back %d ms, want -1 and 0", v.Idx, v.Back)
	}

	e, ok := r.back()
	if !ok || e.Frame != 180 {
		t.Fatalf("the first step back answers frame %d, want the newest, 180", e.Frame)
	}
	if e, ok = r.back(); !ok || e.Frame != 120 {
		t.Fatalf("the second step back answers frame %d, want 120", e.Frame)
	}
	if v = r.view(); v.Back != 1000 {
		t.Fatalf("one second back is %d ms, want 1000", v.Back)
	}
	if e, ok = r.back(); !ok || e.Frame != 60 {
		t.Fatalf("the third step back answers frame %d, want the oldest, 60", e.Frame)
	}
	if v = r.view(); v.Back != 2000 {
		t.Fatalf("two seconds back is %d ms, want 2000", v.Back)
	}
	if e, _ = r.forward(); e.Frame != 120 {
		t.Fatalf("forward answers frame %d, want 120", e.Frame)
	}
}

// TestRewindResetEmptiesTheRow: a new game starts with no checkpoints.
func TestRewindResetEmptiesTheRow(t *testing.T) {
	var r rewind
	r.mu.Lock()
	r.max, r.planned = 8, true
	r.add(10, []byte{1})
	r.mu.Unlock()
	r.reset()
	r.mu.Lock()
	frozen, count := r.frozen, len(r.entries)
	r.mu.Unlock()
	if frozen || count != 0 {
		t.Fatalf("reset left %d checkpoints and frozen=%v, want an empty open row", count, frozen)
	}
}
