// Copyright (C) 2026 IOTech Ltd

package common

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMetricsDashboardLastDuration_TheTenChoicesKeepTheirDurations(t *testing.T) {
	tests := []struct {
		last string
		want time.Duration
	}{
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
	for _, tt := range tests {
		t.Run(tt.last, func(t *testing.T) {
			got, ok := MetricsDashboardLastDuration(tt.last)
			assert.True(t, ok)
			assert.Equal(t, tt.want, got)
		})
	}
	choices := make([]string, len(MetricsDashboardLastChoices))
	for i, c := range MetricsDashboardLastChoices {
		choices[i] = c.Last
	}
	assert.Equal(t, []string{"5m", "15m", "30m", "1h", "2h", "3h", "6h", "12h", "24h", "2d"}, choices)
	assert.Equal(t, "5m", DefaultMetricsDashboardRangeLast)
}

func TestMetricsDashboardLastDuration_AnyWholeNumberOfSecondsMinutesHoursOrDays(t *testing.T) {
	tests := []struct {
		last string
		want time.Duration
	}{
		{"30s", 30 * time.Second},
		{"90m", 90 * time.Minute},
		{"36h", 36 * time.Hour},
		{"7d", 7 * 24 * time.Hour},
		{"1d", 24 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.last, func(t *testing.T) {
			got, ok := MetricsDashboardLastDuration(tt.last)
			assert.True(t, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMetricsDashboardLastDuration_RefusesMalformedLast(t *testing.T) {
	for _, last := range []string{"", "0m", "05m", "1.5h", "-5m", "7w", "5", "m", " 5m", "90x"} {
		t.Run(last, func(t *testing.T) {
			got, ok := MetricsDashboardLastDuration(last)
			assert.False(t, ok)
			assert.Zero(t, got)
		})
	}
}

func TestMetricsDashboardLastDuration_BoundedByWhatADurationHolds(t *testing.T) {
	accepted := []struct {
		last string
		want time.Duration
	}{
		{"106751d", 106751 * 24 * time.Hour},
		{"2562047h", 2562047 * time.Hour},
	}
	for _, tt := range accepted {
		t.Run(tt.last, func(t *testing.T) {
			got, ok := MetricsDashboardLastDuration(tt.last)
			assert.True(t, ok)
			assert.Equal(t, tt.want, got)
		})
	}
	for _, last := range []string{"200000d", "2562048h", "99999999999999999999d"} {
		t.Run(last, func(t *testing.T) {
			assert.NotPanics(t, func() {
				got, ok := MetricsDashboardLastDuration(last)
				assert.False(t, ok)
				assert.Zero(t, got)
			})
		})
	}
}
