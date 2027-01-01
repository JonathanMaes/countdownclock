package ll2

import "testing"

func TestThresholdPassCheck(t *testing.T) {
	threshold := NewThreshold([]int64{180, 60, -60, -180}, 200)

	if !threshold.PassCheck(170) {
		t.Fatal("crossing 180 should trigger")
	}
	if threshold.PassCheck(181) {
		t.Fatal("the same threshold should not trigger twice in a row")
	}
	if !threshold.PassCheck(50) {
		t.Fatal("crossing 60 should trigger after crossing 180")
	}
}
