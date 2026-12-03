// Copyright (C) 2026 IOTech Ltd

package common

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMetricsDashboardLastDuration(t *testing.T) {
	expected := map[string]time.Duration{
		"5m": 5 * time.Minute, "15m": 15 * time.Minute, "30m": 30 * time.Minute,
		"1h": time.Hour, "2h": 2 * time.Hour, "3h": 3 * time.Hour, "6h": 6 * time.Hour,
		"12h": 12 * time.Hour, "24h": 24 * time.Hour, "2d": 48 * time.Hour,
	}
	assert.Len(t, MetricsDashboardLastChoices, len(expected))
	for last, d := range expected {
		got, ok := MetricsDashboardLastDuration(last)
		assert.True(t, ok, last)
		assert.Equal(t, d, got, last)
	}
	for last, d := range map[string]time.Duration{"30s": 30 * time.Second, "90m": 90 * time.Minute, "36h": 36 * time.Hour, "7d": 7 * 24 * time.Hour, "1d": 24 * time.Hour} {
		got, ok := MetricsDashboardLastDuration(last)
		assert.True(t, ok, last)
		assert.Equal(t, d, got, last)
	}
	for _, last := range []string{"", "0m", "05m", "1.5h", "-5m", "7w", "5", "m", " 5m", "200000d", "99999999999999999999d"} {
		_, ok := MetricsDashboardLastDuration(last)
		assert.False(t, ok, last)
	}
	assert.Equal(t, MetricsDashboardLastChoices[0].Last, DefaultMetricsDashboardRangeLast)
}
