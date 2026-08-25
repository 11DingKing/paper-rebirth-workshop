package clock

import (
	"testing"
	"time"
)

func TestRealClock(t *testing.T) {
	before := time.Now()
	got := Real{}.Now()
	after := time.Now()
	if got.Before(before) || got.After(after) {
		t.Fatalf("clock=%v", got)
	}
	if got.Location() != time.UTC {
		t.Fatalf("location=%v", got.Location())
	}
}
func TestFixedClock(t *testing.T) {
	want := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	f := Fixed{T: want}
	if !f.Now().Equal(want) {
		t.Fatalf("got=%v", f.Now())
	}
	if !f.Now().Equal(f.Now()) {
		t.Fatal("fixed clock moved")
	}
}
func TestClockInterface(t *testing.T) {
	var c Clock = Fixed{T: time.Unix(0, 0).UTC()}
	if c.Now().Unix() != 0 {
		t.Fatal("interface clock wrong")
	}
}
