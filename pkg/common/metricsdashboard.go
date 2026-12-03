// Copyright (C) 2026 IOTech Ltd

package common

import (
	"strconv"
	"time"
)

// MetricsDashboardLastChoice is one relative time range a metrics dashboard may show, such as the last 5 minutes
type MetricsDashboardLastChoice struct {
	Last     string
	Duration time.Duration
}

// MetricsDashboardLastChoices lists the menu's common relative ranges, in the order the Data Dashboard offers them. They
// are not the only valid values: see MetricsDashboardLastDuration.
var MetricsDashboardLastChoices = []MetricsDashboardLastChoice{
	{"5m", 5 * time.Minute},
	{"15m", 15 * time.Minute},
	{"30m", 30 * time.Minute},
	{"1h", time.Hour},
	{"2h", 2 * time.Hour},
	{"3h", 3 * time.Hour},
	{"6h", 6 * time.Hour},
	{"12h", 12 * time.Hour},
	{"24h", 24 * time.Hour},
	{"2d", 48 * time.Hour},
}

// DefaultMetricsDashboardRangeLast is the range of a metrics dashboard created without one
const DefaultMetricsDashboardRangeLast = "5m"

// MetricsDashboardLastMax is the longest relative range: the largest whole number of hours a Go time.Duration (int64
// nanoseconds, about 292 years) holds, so a longer last would overflow it. It is not a product limit.
const MetricsDashboardLastMax = 2562047 * time.Hour

var metricsDashboardLastUnits = map[byte]time.Duration{
	's': time.Second,
	'm': time.Minute,
	'h': time.Hour,
	'd': 24 * time.Hour,
}

// MetricsDashboardLastDuration returns the duration of a relative range: a positive whole number with no sign or
// leading zero followed by s, m, h or d, at most MetricsDashboardLastMax. It returns false for any other value.
func MetricsDashboardLastDuration(last string) (time.Duration, bool) {
	n, unit, ok := ParseMetricsDashboardLast(last)
	if !ok || n > int64(MetricsDashboardLastMax/unit) {
		return 0, false
	}
	return time.Duration(n) * unit, true
}

// ParseMetricsDashboardLast splits a relative range into its number and unit without bounding it; the number is
// math.MaxInt64 when it does not fit an int64. ok is false when last is not a whole number of s, m, h or d.
func ParseMetricsDashboardLast(last string) (n int64, unit time.Duration, ok bool) {
	if len(last) < 2 || last[0] < '1' || last[0] > '9' {
		return 0, 0, false
	}
	unit, ok = metricsDashboardLastUnits[last[len(last)-1]]
	if !ok {
		return 0, 0, false
	}
	digits := last[:len(last)-1]
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, 0, false
		}
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		n = 1<<63 - 1
	}
	return n, unit, true
}
