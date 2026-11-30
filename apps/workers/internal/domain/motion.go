package domain

import "time"

const (
	MotionMoving  = "moving"
	MotionStopped = "stopped"
	MotionUnknown = "unknown"
)

// MotionResult is the HOT motion fields derived from speed + previous stopped_since.
type MotionResult struct {
	Status       string
	StoppedSince *time.Time
}

// ComputeMotion applies SPEC-30-02 / SPEC-10-04:
//   - speed < threshold → stopped; keep stopped_since or set now if null
//   - speed >= threshold → moving; clear stopped_since
//   - null speed → unknown; clear stopped_since (MVP)
func ComputeMotion(speedKmh *float64, threshold float64, prevStoppedSince *time.Time, now time.Time) MotionResult {
	if speedKmh == nil {
		return MotionResult{Status: MotionUnknown, StoppedSince: nil}
	}
	if *speedKmh < threshold {
		since := prevStoppedSince
		if since == nil {
			t := now.UTC()
			since = &t
		}
		return MotionResult{Status: MotionStopped, StoppedSince: since}
	}
	return MotionResult{Status: MotionMoving, StoppedSince: nil}
}
