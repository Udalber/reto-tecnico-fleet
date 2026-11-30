package domain

import (
	"testing"
	"time"
)

func TestComputeMotion(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	prev := now.Add(-10 * time.Minute)
	speedStopped := 0.5
	speedMoving := 12.0

	t.Run("null speed unknown clears stopped", func(t *testing.T) {
		got := ComputeMotion(nil, 1.0, &prev, now)
		if got.Status != MotionUnknown || got.StoppedSince != nil {
			t.Fatalf("got %+v", got)
		}
	})

	t.Run("stopped sets stopped_since when null", func(t *testing.T) {
		got := ComputeMotion(&speedStopped, 1.0, nil, now)
		if got.Status != MotionStopped || got.StoppedSince == nil || !got.StoppedSince.Equal(now) {
			t.Fatalf("got %+v", got)
		}
	})

	t.Run("stopped keeps previous stopped_since", func(t *testing.T) {
		got := ComputeMotion(&speedStopped, 1.0, &prev, now)
		if got.Status != MotionStopped || got.StoppedSince == nil || !got.StoppedSince.Equal(prev) {
			t.Fatalf("got %+v", got)
		}
	})

	t.Run("moving clears stopped_since", func(t *testing.T) {
		got := ComputeMotion(&speedMoving, 1.0, &prev, now)
		if got.Status != MotionMoving || got.StoppedSince != nil {
			t.Fatalf("got %+v", got)
		}
	})
}
