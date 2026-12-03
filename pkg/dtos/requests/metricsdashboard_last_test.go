// Copyright (C) 2026 IOTech Ltd

package requests

import (
	"encoding/json"
	"testing"

	"github.com/edgexfoundry/go-mod-core-contracts/v4/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetricsDashboardRequests_MalformedLastNamesTheFormat(t *testing.T) {
	tests := []struct {
		name   string
		target func() json.Unmarshaler
		body   string
		want   string
	}{
		{"update dashboard", func() json.Unmarshaler { return &UpdateMetricsDashboardRequest{} },
			`{"apiVersion":"v3","range":{"last":"90x"}}`,
			"range last 90x is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"update panel", func() json.Unmarshaler { return &UpdateMetricsDashboardPanelRequest{} },
			`{"apiVersion":"v3","range":{"last":"90x"}}`,
			"range last 90x is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"add dashboard whose panel has it", func() json.Unmarshaler { return &AddMetricsDashboardRequest{} },
			`{"apiVersion":"v3","dashboard":{"name":"d","range":{"last":"5m"},"panels":[{"title":"Boiler","chartType":"line","select":[{"tag":"hs4:t"}],"range":{"last":"90x"}}]}}`,
			"panel Boiler -> range last 90x is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"add panel", func() json.Unmarshaler { return &AddMetricsDashboardPanelRequest{} },
			`{"apiVersion":"v3","panel":{"title":"Boiler","chartType":"line","select":[{"tag":"hs4:t"}],"range":{"last":"90x"}}}`,
			"panel Boiler -> range last 90x is not a whole number of s, m, h or d, such as 5m or 7d"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := json.Unmarshal([]byte(tt.body), tt.target())
			require.Error(t, err)
			assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
			assert.Equal(t, tt.want, err.Error())
		})
	}
}

func TestMetricsDashboardRequests_AcceptWidenedLast(t *testing.T) {
	tests := []struct {
		name   string
		target func() json.Unmarshaler
		body   string
	}{
		{"update dashboard", func() json.Unmarshaler { return &UpdateMetricsDashboardRequest{} },
			`{"apiVersion":"v3","range":{"last":"90m"}}`},
		{"update panel", func() json.Unmarshaler { return &UpdateMetricsDashboardPanelRequest{} },
			`{"apiVersion":"v3","range":{"last":"36h"}}`},
		{"add dashboard", func() json.Unmarshaler { return &AddMetricsDashboardRequest{} },
			`{"apiVersion":"v3","dashboard":{"name":"d","range":{"last":"8h"},"panels":[{"title":"Boiler","chartType":"line","select":[{"tag":"hs4:t"}],"range":{"last":"7d"}}]}}`},
		{"add panel", func() json.Unmarshaler { return &AddMetricsDashboardPanelRequest{} },
			`{"apiVersion":"v3","panel":{"title":"Boiler","chartType":"line","select":[{"tag":"hs4:t"}],"range":{"last":"30s"}}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NoError(t, json.Unmarshal([]byte(tt.body), tt.target()))
		})
	}
}
