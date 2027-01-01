package ll2

import "math"

type Threshold struct {
	thresholds          []int64 // List of thresholds where Threshold.check() returns true if passed
	value               int64   // Last seen value
	lastThresholdPassed int64   // Used to make sure we don't activate the same threshold twice in row
	hasLastThreshold    bool
}

// Given a list of threshold values, calling Threshold.pass_check(value) will check if <value> passes any of
// those thresholds when coming from the <old_value> of the previous self.pass_check(old_value) call
// (most recently passed threshold is disabled until another is passed, so <len(thresholds)> must be >= 2).
func NewThreshold(thresholds []int64, start_value int64) Threshold {
	return Threshold{thresholds: thresholds, value: start_value}
}

// Returns true if a threshold was passed/reached when going from t.value to value.
func (t *Threshold) PassCheck(value int64) bool {
	var thresholds_passed []int64
	for _, threshold := range t.thresholds {
		if (threshold-value)*(threshold-t.value) <= 0 && t.value != threshold {
			thresholds_passed = append(thresholds_passed, threshold)
		}
	}
	t.value = value

	if len(thresholds_passed) == 0 {
		return false
	}
	if t.hasLastThreshold && len(thresholds_passed) == 1 &&
		t.lastThresholdPassed == thresholds_passed[0] {
		return false // The only threshold passed now is the previously passed
	}

	// Find the nearest passed threshold and return True
	var mindist int64
	mindist = math.MaxInt64
	for _, threshold := range thresholds_passed {
		dist := threshold - value
		dist = max(dist, -dist)
		if dist < mindist {
			mindist = dist
			t.lastThresholdPassed = threshold
		}
	}
	t.hasLastThreshold = true
	return true
}

func (t *Threshold) Len() int {
	return len(t.thresholds)
}

func (t *Threshold) Thresholds() []int64 {
	return t.thresholds
}
