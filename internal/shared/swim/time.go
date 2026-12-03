package swim

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParseTimeToMS converts swimming time strings ("mm:ss.cc", "mm.ss.cc", or "ss.cc") to milliseconds.
// Returns 0 and false for NT, DQ, DNS, DNF, or empty strings.
func ParseTimeToMS(raw string) (int, bool) {
	s := strings.TrimSpace(strings.ToUpper(raw))
	if s == "" || s == "NT" || s == "DQ" || s == "DNS" || s == "DNF" || s == "99.99.99" {
		return 0, false
	}

	// Normalize separators: mm:ss.cc -> [mm, ss, cc]
	s = strings.ReplaceAll(s, ":", ".")
	parts := strings.Split(s, ".")
	switch len(parts) {
	case 2: // ss.cc
		sec, err1 := strconv.Atoi(parts[0])
		centi, err2 := strconv.Atoi(padRight2(parts[1]))
		if err1 != nil || err2 != nil || sec < 0 || centi < 0 {
			return 0, false
		}
		return sec*1000 + centi*10, true
	case 3: // mm.ss.cc
		min, err1 := strconv.Atoi(parts[0])
		sec, err2 := strconv.Atoi(parts[1])
		centi, err3 := strconv.Atoi(padRight2(parts[2]))
		if err1 != nil || err2 != nil || err3 != nil || min < 0 || sec < 0 || centi < 0 {
			return 0, false
		}
		return (min*60+sec)*1000 + centi*10, true
	default:
		return 0, false
	}
}

// FormatMSToTime formats milliseconds into "mm:ss.cc" (e.g. 01:02.34).
func FormatMSToTime(ms int) string {
	if ms <= 0 {
		return "NT"
	}
	totalCenti := ms / 10
	centi := totalCenti % 100
	totalSec := totalCenti / 100
	sec := totalSec % 60
	min := totalSec / 60
	return fmt.Sprintf("%02d:%02d.%02d", min, sec, centi)
}

// WorldAquaticsPoints computes World Aquatics (formerly FINA) points: P = floor(1000 * (B / T)^3).
func WorldAquaticsPoints(baseTimeMS, swimTimeMS int) int {
	if baseTimeMS <= 0 || swimTimeMS <= 0 {
		return 0
	}
	ratio := float64(baseTimeMS) / float64(swimTimeMS)
	return int(math.Floor(1000.0 * math.Pow(ratio, 3)))
}

func padRight2(s string) string {
	if len(s) == 1 {
		return s + "0"
	}
	if len(s) > 2 {
		return s[:2]
	}
	return s
}
