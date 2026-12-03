// Copyright (C) 2026 IOTech Ltd

package dtos

import (
	"testing"

	"github.com/edgexfoundry/go-mod-core-contracts/v4/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func assertRangeRefused(t *testing.T, r MetricsDashboardRange, want string) {
	t.Helper()
	var err error
	require.NotPanics(t, func() { err = r.Validate() })
	require.Error(t, err)
	assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
	assert.Equal(t, want, err.Error())
}

func TestMetricsDashboardRangeValidate_TheTenChoicesStayValid(t *testing.T) {
	for _, last := range []string{"5m", "15m", "30m", "1h", "2h", "3h", "6h", "12h", "24h", "2d"} {
		t.Run(last, func(t *testing.T) {
			assert.NoError(t, MetricsDashboardRange{Last: last}.Validate())
			d := validMetricsDashboard()
			d.Range = MetricsDashboardRange{Last: last}
			assert.NoError(t, d.Validate())
		})
	}
}

func TestMetricsDashboardRangeValidate_AcceptsAnyWholeNumberOfSecondsMinutesHoursOrDays(t *testing.T) {
	for _, last := range []string{"30s", "90m", "36h", "7d", "1d"} {
		t.Run(last, func(t *testing.T) {
			assert.NoError(t, MetricsDashboardRange{Last: last}.Validate())

			d := validMetricsDashboard()
			d.Range = MetricsDashboardRange{Last: last}
			assert.NoError(t, d.Validate(), "dashboard range")

			p := validMetricsDashboardPanel()
			p.Range = &MetricsDashboardRange{Last: last}
			assert.NoError(t, p.Validate(), "panel range")
		})
	}
}

func TestMetricsDashboardRangeValidate_RefusesMalformedLastNamingTheFormat(t *testing.T) {
	tests := []struct {
		last, want string
	}{
		{"0m", "range last 0m is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"05m", "range last 05m is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"1.5h", "range last 1.5h is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"-5m", "range last -5m is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"7w", "range last 7w is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"5", "range last 5 is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"m", "range last m is not a whole number of s, m, h or d, such as 5m or 7d"},
		{" 5m", "range last  5m is not a whole number of s, m, h or d, such as 5m or 7d"},
	}
	for _, tt := range tests {
		t.Run(tt.last, func(t *testing.T) {
			assertRangeRefused(t, MetricsDashboardRange{Last: tt.last}, tt.want)
		})
	}
}

func TestMetricsDashboardRangeValidate_RefusesLastLongerThanADurationHolds(t *testing.T) {
	tests := []struct {
		last, want string
	}{
		{"200000d", "range last 200000d is longer than 2562047h"},
		{"2562048h", "range last 2562048h is longer than 2562047h"},
		{"99999999999999999999d", "range last 99999999999999999999d is longer than 2562047h"},
	}
	for _, tt := range tests {
		t.Run(tt.last, func(t *testing.T) {
			assertRangeRefused(t, MetricsDashboardRange{Last: tt.last}, tt.want)
		})
	}
	for _, last := range []string{"106751d", "2562047h"} {
		t.Run(last, func(t *testing.T) {
			assert.NoError(t, MetricsDashboardRange{Last: last}.Validate())
		})
	}
}

func TestMetricsDashboardRangeValidate_WidenedLastBesideAWindowStillRefused(t *testing.T) {
	assertRangeRefused(t, MetricsDashboardRange{Last: "90m", Start: 1, End: 2}, "range needs either last or start and end")
}
