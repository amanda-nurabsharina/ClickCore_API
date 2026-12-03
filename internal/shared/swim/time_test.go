package swim

import "testing"

func TestParseAndFormatTime(t *testing.T) {
	ms, ok := ParseTimeToMS("01:02.34")
	if !ok || ms != 62340 {
		t.Fatalf("expected 62340ms, got %d (ok=%v)", ms, ok)
	}
	if formatted := FormatMSToTime(ms); formatted != "01:02.34" {
		t.Fatalf("expected 01:02.34, got %s", formatted)
	}

	ms2, ok := ParseTimeToMS("28.5")
	if !ok || ms2 != 28500 {
		t.Fatalf("expected 28500ms, got %d (ok=%v)", ms2, ok)
	}

	if _, ok := ParseTimeToMS("NT"); ok {
		t.Fatalf("expected NT to return ok=false")
	}
}

func TestWorldAquaticsPoints(t *testing.T) {
	// Equal to base time -> 1000 pts
	if pts := WorldAquaticsPoints(21000, 21000); pts != 1000 {
		t.Fatalf("expected 1000, got %d", pts)
	}
	// Slower time -> fewer points
	if pts := WorldAquaticsPoints(21000, 26000); pts <= 0 || pts >= 1000 {
		t.Fatalf("expected points between 1 and 999, got %d", pts)
	}
}
