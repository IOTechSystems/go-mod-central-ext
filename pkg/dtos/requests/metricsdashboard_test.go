// Copyright (C) 2026 IOTech Ltd

package requests

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/IOTechSystems/go-mod-central-ext/v4/pkg/dtos"

	"github.com/edgexfoundry/go-mod-core-contracts/v4/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetricsDashboardRequests_NeedApiVersion(t *testing.T) {
	bodies := map[string]string{
		"add dashboard":    `{"dashboard":{"name":"d"}}`,
		"update dashboard": `{"name":"d"}`,
		"add panel":        `{"panel":{"title":"t","chartType":"line","select":[{"tag":"hs4:t"}]}}`,
		"update panel":     `{"title":"t"}`,
	}
	targets := map[string]func() json.Unmarshaler{
		"add dashboard":    func() json.Unmarshaler { return &AddMetricsDashboardRequest{} },
		"update dashboard": func() json.Unmarshaler { return &UpdateMetricsDashboardRequest{} },
		"add panel":        func() json.Unmarshaler { return &AddMetricsDashboardPanelRequest{} },
		"update panel":     func() json.Unmarshaler { return &UpdateMetricsDashboardPanelRequest{} },
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			err := json.Unmarshal([]byte(body), targets[name]())
			require.Error(t, err)
			assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))

			withVersion := `{"apiVersion":"v3",` + body[1:]
			assert.NoError(t, json.Unmarshal([]byte(withVersion), targets[name]()))
		})
	}
}

func TestUpdateMetricsDashboardRequest_NeedsAChange(t *testing.T) {
	var req UpdateMetricsDashboardRequest
	err := json.Unmarshal([]byte(`{"apiVersion":"v3"}`), &req)
	require.Error(t, err)
	assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
	assert.Contains(t, err.Error(), "pinned")

	for _, body := range []string{
		`{"apiVersion":"v3","name":"n"}`,
		`{"apiVersion":"v3","description":""}`,
		`{"apiVersion":"v3","range":{"last":"1h"}}`,
		`{"apiVersion":"v3","pinned":true}`,
		`{"apiVersion":"v3","pinned":false}`,
	} {
		assert.NoError(t, json.Unmarshal([]byte(body), &UpdateMetricsDashboardRequest{}), body)
	}
}

func TestUpdateMetricsDashboardRequest_PinnedAlone(t *testing.T) {
	for _, pinned := range []bool{true, false} {
		var req UpdateMetricsDashboardRequest
		require.NoError(t, json.Unmarshal([]byte(fmt.Sprintf(`{"apiVersion":"v3","pinned":%t}`, pinned)), &req))
		require.NotNil(t, req.Pinned)
		assert.Equal(t, pinned, *req.Pinned)
		assert.Nil(t, req.Name)
	}
}

func TestUpdateMetricsDashboardPanelRequest_NeedsAChange(t *testing.T) {
	var req UpdateMetricsDashboardPanelRequest
	err := json.Unmarshal([]byte(`{"apiVersion":"v3"}`), &req)
	require.Error(t, err)
	assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
	assert.Equal(t, "the update sets none of title, chartType, select, layout, valueMapping, rightAxisUnits, resourceLabels and range", err.Error())

	for _, body := range []string{
		`{"apiVersion":"v3","title":"t"}`,
		`{"apiVersion":"v3","chartType":"bar"}`,
		`{"apiVersion":"v3","select":[{"tag":"hs4:t"}]}`,
		`{"apiVersion":"v3","layout":{"x":0,"y":0,"w":6,"h":4}}`,
		`{"apiVersion":"v3","valueMapping":{"Run Status":{"0":"Stopped","":"Empty","1":""}," ":{}}}`,
		`{"apiVersion":"v3","rightAxisUnits":["%",""," ","%"]}`,
		`{"apiVersion":"v3","valueMapping":{}}`,
		`{"apiVersion":"v3","rightAxisUnits":[]}`,
		`{"apiVersion":"v3","resourceLabels":{"Boiler-1":{"Temperature":"Boiler 1 water"}}}`,
		`{"apiVersion":"v3","resourceLabels":{}}`,
		`{"apiVersion":"v3","range":{"last":"24h"}}`,
		`{"apiVersion":"v3","range":{"start":1000,"end":2000}}`,
		`{"apiVersion":"v3","range":{}}`,
	} {
		assert.NoError(t, json.Unmarshal([]byte(body), &UpdateMetricsDashboardPanelRequest{}), body)
	}
}

func TestUpdateMetricsDashboardPanelRequest_SetsAndClears(t *testing.T) {
	var set UpdateMetricsDashboardPanelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"apiVersion":"v3","valueMapping":{"Run Status":{"0":"Stopped"}},"rightAxisUnits":["%"]}`), &set))
	require.NotNil(t, set.ValueMapping)
	require.NotNil(t, set.RightAxisUnits)
	assert.Equal(t, map[string]map[string]string{"Run Status": {"0": "Stopped"}}, *set.ValueMapping)
	assert.Equal(t, []string{"%"}, *set.RightAxisUnits)

	var cleared UpdateMetricsDashboardPanelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"apiVersion":"v3","valueMapping":{},"rightAxisUnits":[]}`), &cleared))
	require.NotNil(t, cleared.ValueMapping, "{} clears, it is not absent")
	require.NotNil(t, cleared.RightAxisUnits, "[] clears, it is not absent")
	assert.Empty(t, *cleared.ValueMapping)
	assert.Empty(t, *cleared.RightAxisUnits)
	out, err := json.Marshal(cleared)
	require.NoError(t, err)
	assert.Contains(t, string(out), `"valueMapping":{}`)
	assert.Contains(t, string(out), `"rightAxisUnits":[]`)

	var untouched UpdateMetricsDashboardPanelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"apiVersion":"v3","title":"t"}`), &untouched))
	assert.Nil(t, untouched.ValueMapping)
	assert.Nil(t, untouched.RightAxisUnits)
	out, err = json.Marshal(untouched)
	require.NoError(t, err)
	assert.NotContains(t, string(out), `"valueMapping"`)
	assert.NotContains(t, string(out), `"rightAxisUnits"`)
}

func TestUpdateMetricsDashboardPanelRequest_OldFieldsAreNoChange(t *testing.T) {
	for _, body := range []string{
		`{"apiVersion":"v3","tags":["hs4:t"]}`,
		`{"apiVersion":"v3","devices":["d"]}`,
		`{"apiVersion":"v3","points":[{"deviceName":"d","resourceName":"r"}]}`,
	} {
		err := json.Unmarshal([]byte(body), &UpdateMetricsDashboardPanelRequest{})
		require.Error(t, err, body)
		assert.Equal(t, "the update sets none of title, chartType, select, layout, valueMapping, rightAxisUnits, resourceLabels and range", err.Error(), body)
	}
}

func TestAddMetricsDashboardPanelRequest_DropsId(t *testing.T) {
	var req AddMetricsDashboardPanelRequest
	body := `{"apiVersion":"v3","panel":{"id":"mine","title":"t","chartType":"line","select":[{"tag":"hs4:t"}]}}`
	require.NoError(t, json.Unmarshal([]byte(body), &req))
	tag := "hs4:t"
	assert.Equal(t, dtos.MetricsDashboardPanelInput{Title: "t", ChartType: "line", Select: []dtos.MetricsDashboardSelector{{Tag: &tag}}}, req.Panel)
	out, err := json.Marshal(req)
	require.NoError(t, err)
	assert.NotContains(t, string(out), "mine")
}

func panelLayoutDecoders(layout string) map[string]func() (*dtos.MetricsDashboardLayoutInput, []byte, error) {
	return map[string]func() (*dtos.MetricsDashboardLayoutInput, []byte, error){
		"add": func() (*dtos.MetricsDashboardLayoutInput, []byte, error) {
			var req AddMetricsDashboardPanelRequest
			err := json.Unmarshal([]byte(`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"tag":"hs4:t"}],"layout":`+layout+`}}`), &req)
			out, _ := json.Marshal(req)
			return req.Panel.Layout, out, err
		},
		"update": func() (*dtos.MetricsDashboardLayoutInput, []byte, error) {
			var req UpdateMetricsDashboardPanelRequest
			err := json.Unmarshal([]byte(`{"apiVersion":"v3","title":"t","layout":`+layout+`}`), &req)
			out, _ := json.Marshal(req)
			return req.Layout, out, err
		},
	}
}

func TestMetricsDashboardPanelRequests_LayoutValuesAreEachOptional(t *testing.T) {
	zero, two, three, four, six, twelve := 0, 2, 3, 4, 6, 12
	tests := []struct {
		name, layout string
		want         dtos.MetricsDashboardLayoutInput
	}{
		{"none", `{}`, dtos.MetricsDashboardLayoutInput{}},
		{"all", `{"x":6,"y":0,"w":6,"h":4}`, dtos.MetricsDashboardLayoutInput{X: &six, Y: &zero, W: &six, H: &four}},
		{"size only", `{"w":3,"h":2}`, dtos.MetricsDashboardLayoutInput{W: &three, H: &two}},
		{"place only, x 0 sent", `{"x":0,"y":4}`, dtos.MetricsDashboardLayoutInput{X: &zero, Y: &four}},
		{"x 0 only", `{"x":0}`, dtos.MetricsDashboardLayoutInput{X: &zero}},
		{"y only", `{"y":4}`, dtos.MetricsDashboardLayoutInput{Y: &four}},
		{"full width only", `{"w":12}`, dtos.MetricsDashboardLayoutInput{W: &twelve}},
		{"all four 0", `{"x":0,"y":0,"w":0,"h":0}`, dtos.MetricsDashboardLayoutInput{X: &zero, Y: &zero, W: &zero, H: &zero}},
	}
	for _, tt := range tests {
		for action, decode := range panelLayoutDecoders(tt.layout) {
			t.Run(action+" "+tt.name, func(t *testing.T) {
				got, encoded, err := decode()
				require.NoError(t, err)
				require.NotNil(t, got)
				assert.Equal(t, tt.want, *got)
				assert.Contains(t, string(encoded), `"layout":`+tt.layout, "encoding sends the values set and no other")
			})
		}
	}
}

func TestMetricsDashboardPanelRequests_WithoutALayoutSendNone(t *testing.T) {
	tag := "hs4:t"
	for _, req := range []any{
		AddMetricsDashboardPanelRequest{Panel: dtos.MetricsDashboardPanelInput{Title: "t", ChartType: "line", Select: []dtos.MetricsDashboardSelector{{Tag: &tag}}}},
		UpdateMetricsDashboardPanelRequest{Title: &tag},
	} {
		out, err := json.Marshal(req)
		require.NoError(t, err)
		assert.NotContains(t, string(out), "layout")
	}
}

func TestMetricsDashboardPanelRequests_RefuseALayoutValueOffTheGrid(t *testing.T) {
	for _, layout := range []string{
		`{"x":-1}`,
		`{"x":12}`,
		`{"y":-1}`,
		`{"w":0}`,
		`{"w":-1}`,
		`{"w":13}`,
		`{"h":0}`,
		`{"h":-1}`,
		`{"w":0,"h":0}`,
		`{"x":0,"y":0,"w":0}`,
		`{"x":0,"y":0,"w":0,"h":4}`,
		`{"x":0,"y":0,"w":6,"h":0}`,
		`{"x":0,"y":1,"w":0,"h":0}`,
		`{"x":7,"w":6}`,
		`{"x":10,"y":0,"w":6,"h":4}`,
	} {
		for action, decode := range panelLayoutDecoders(layout) {
			t.Run(action+" "+layout, func(t *testing.T) {
				_, _, err := decode()
				require.Error(t, err)
				assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
				assert.Contains(t, err.Error(), "layout "+layout+" is outside the 12-column grid")
			})
		}
	}
}

func TestUpdateMetricsDashboardPanelRequest_AnEmptyLayoutIsNoChange(t *testing.T) {
	err := json.Unmarshal([]byte(`{"apiVersion":"v3","layout":{}}`), &UpdateMetricsDashboardPanelRequest{})
	require.Error(t, err)
	assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
	assert.Equal(t, "the update sets none of title, chartType, select, layout, valueMapping, rightAxisUnits, resourceLabels and range", err.Error())
}

func TestMetricsDashboardRequests_CheckTheFieldsSent(t *testing.T) {
	refused := map[string][]string{
		"add dashboard": {
			`{"apiVersion":"v3","dashboard":{"name":" "}}`,
			`{"apiVersion":"v3","dashboard":{"name":"d","range":{"last":"90x"}}}`,
			`{"apiVersion":"v3","dashboard":{"name":"d","range":{"end":1000}}}`,
			`{"apiVersion":"v3","dashboard":{"name":"d","panels":[{"title":"t","chartType":"line","select":[]}]}}`,
			`{"apiVersion":"v3","dashboard":{"name":"d","panels":[{"title":"t","chartType":"line","tags":["hs4:t"]}]}}`,
			`{"apiVersion":"v3","dashboard":{"name":"d","panels":[{"id":"p","title":"a","chartType":"line","select":[{"tag":"hs4:t"}]},{"id":"p","title":"b","chartType":"line","select":[{"tag":"hs4:t"}]}]}}`,
		},
		"update dashboard": {
			`{"apiVersion":"v3","name":""}`,
			`{"apiVersion":"v3","range":{}}`,
			`{"apiVersion":"v3","range":{"last":"90x"}}`,
			`{"apiVersion":"v3","range":{"start":1000}}`,
			`{"apiVersion":"v3","range":{"start":2000,"end":1000}}`,
		},
		"add panel": {
			`{"apiVersion":"v3","panel":{"chartType":"line","select":[{"tag":"hs4:t"}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","select":[{"tag":"hs4:t"}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line"}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"tag":"no-colon"}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"deviceName":"d"}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"deviceName":"d","profileName":"p","tag":"hs4:t"}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"deviceName":"","tag":"hs4:t"}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"profileName":" ","resourceName":"r"}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"resourceName":""}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"tag":"hs4:t"}],"layout":{"x":10,"y":0,"w":6,"h":4}}}`,
		},
		"update panel": {
			`{"apiVersion":"v3","title":" "}`,
			`{"apiVersion":"v3","chartType":""}`,
			`{"apiVersion":"v3","select":[]}`,
			`{"apiVersion":"v3","select":[{"tag":"hs4:"}]}`,
			`{"apiVersion":"v3","select":[{"deviceName":"","tag":"hs4:t"}]}`,
			`{"apiVersion":"v3","select":[{"profileName":"p"}]}`,
			`{"apiVersion":"v3","select":[{"deviceName":"d","profileName":"p","resourceName":"r"}]}`,
			`{"apiVersion":"v3","layout":{"x":-1,"y":0,"w":6,"h":4}}`,
		},
	}
	accepted := map[string][]string{
		"add dashboard": {
			`{"apiVersion":"v3","dashboard":{"name":"d"}}`,
			`{"apiVersion":"v3","dashboard":{"name":"d","range":{"start":1000,"end":2000},"panels":[{"title":"t","chartType":"line","select":[{"tag":"hs4:t"},{"profileName":"Johnson-BMS","resourceName":"Lobby IAQ Sensor"}]}]}}`,
		},
		"add panel": {
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"deviceName":"J","resourceName":"Lobby IAQ Sensor"}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"resourceName":"Lobby IAQ Sensor","tag":"hs4:co2"}]}}`,
			`{"apiVersion":"v3","panel":{"title":"t","chartType":"line","select":[{"tag":"hs4:co2"},{"tag":"hs4:co2"}]}}`,
		},
		"update panel": {
			`{"apiVersion":"v3","layout":{"x":0,"y":0,"w":0,"h":0}}`,
			`{"apiVersion":"v3","select":[{"tag":"hs4:t"},{"tag":"hs4:t"}]}`,
			`{"apiVersion":"v3","select":[{"deviceName":"d","tag":"hs4:t"}]}`,
			`{"apiVersion":"v3","select":[{"profileName":"p","resourceName":"r"}]}`,
		},
	}
	targets := map[string]func() json.Unmarshaler{
		"add dashboard":    func() json.Unmarshaler { return &AddMetricsDashboardRequest{} },
		"update dashboard": func() json.Unmarshaler { return &UpdateMetricsDashboardRequest{} },
		"add panel":        func() json.Unmarshaler { return &AddMetricsDashboardPanelRequest{} },
		"update panel":     func() json.Unmarshaler { return &UpdateMetricsDashboardPanelRequest{} },
	}
	for name, bodies := range refused {
		for _, body := range bodies {
			err := json.Unmarshal([]byte(body), targets[name]())
			require.Error(t, err, body)
			assert.Equal(t, errors.KindContractInvalid, errors.Kind(err), body)
		}
	}
	for name, bodies := range accepted {
		for _, body := range bodies {
			assert.NoError(t, json.Unmarshal([]byte(body), targets[name]()), body)
		}
	}
}

func TestAddMetricsDashboardRequest_LeavesTheDashboardAsSent(t *testing.T) {
	var req AddMetricsDashboardRequest
	require.NoError(t, json.Unmarshal([]byte(`{"apiVersion":"v3","dashboard":{"name":"d"}}`), &req))
	assert.Equal(t, dtos.MetricsDashboardRange{}, req.Dashboard.Range)
	assert.Nil(t, req.Dashboard.Panels)
}

func TestUpdateMetricsDashboardPanelRequest_SelectTexts(t *testing.T) {
	tests := map[string]string{
		`{"apiVersion":"v3","select":[]}`:                                                        "at least one selector is required",
		`{"apiVersion":"v3","select":[{"tag":"hs4:t"},{"deviceName":"","tag":"hs4:t"}]}`:         "selector 2 has a blank deviceName",
		`{"apiVersion":"v3","select":[{"profileName":"p"}]}`:                                     "selector 1 needs a resourceName or a tag",
		`{"apiVersion":"v3","select":[{"deviceName":"d","profileName":"p","resourceName":"r"}]}`: "selector 1 sets both deviceName and profileName",
		`{"apiVersion":"v3","select":[{"tag":"x"}]}`:                                             `selector 1: tag "x" is not <key>:<value>`,
	}
	for body, want := range tests {
		err := json.Unmarshal([]byte(body), &UpdateMetricsDashboardPanelRequest{})
		require.Error(t, err, body)
		assert.Equal(t, errors.KindContractInvalid, errors.Kind(err), body)
		assert.Equal(t, want, err.Error(), body)
	}
}

func TestUpdateMetricsDashboardPanelRequest_KeepsSelectAsSent(t *testing.T) {
	var req UpdateMetricsDashboardPanelRequest
	body := `{"apiVersion":"v3","select":[{"deviceName":"b","tag":"hs4:t"},{"resourceName":"r"},{"deviceName":"b","tag":"hs4:t"}]}`
	require.NoError(t, json.Unmarshal([]byte(body), &req))
	require.NotNil(t, req.Select)
	b, tag, r := "b", "hs4:t", "r"
	assert.Equal(t, []dtos.MetricsDashboardSelector{
		{DeviceName: &b, Tag: &tag}, {ResourceName: &r}, {DeviceName: &b, Tag: &tag},
	}, *req.Select)
	assert.Nil(t, req.Title)

	out, err := json.Marshal(UpdateMetricsDashboardPanelRequest{Select: req.Select})
	require.NoError(t, err)
	assert.Contains(t, string(out), `"select":[{"deviceName":"b","tag":"hs4:t"},{"resourceName":"r"},{"deviceName":"b","tag":"hs4:t"}]`)
	assert.NotContains(t, string(out), `"title"`)
}

func TestUpdateMetricsDashboardPanelRequest_ResourceLabelsSetsAndClears(t *testing.T) {
	var set UpdateMetricsDashboardPanelRequest
	body := `{"apiVersion":"v3","resourceLabels":{"Boiler-1":{"Temperature":"Boiler 1 water"},"Boiler-2":{"Temperature":"Boiler 2 water"}}}`
	require.NoError(t, json.Unmarshal([]byte(body), &set))
	require.NotNil(t, set.ResourceLabels)
	assert.Equal(t, map[string]map[string]string{
		"Boiler-1": {"Temperature": "Boiler 1 water"},
		"Boiler-2": {"Temperature": "Boiler 2 water"},
	}, *set.ResourceLabels)

	var cleared UpdateMetricsDashboardPanelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"apiVersion":"v3","resourceLabels":{}}`), &cleared))
	require.NotNil(t, cleared.ResourceLabels, "{} clears, it is not absent")
	assert.Empty(t, *cleared.ResourceLabels)
	out, err := json.Marshal(cleared)
	require.NoError(t, err)
	assert.Contains(t, string(out), `"resourceLabels":{}`)

	var untouched UpdateMetricsDashboardPanelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"apiVersion":"v3","title":"t"}`), &untouched))
	assert.Nil(t, untouched.ResourceLabels)
	out, err = json.Marshal(untouched)
	require.NoError(t, err)
	assert.NotContains(t, string(out), `"resourceLabels"`)
}

func TestUpdateMetricsDashboardPanelRequest_ResourceLabelsNotChecked(t *testing.T) {
	var req UpdateMetricsDashboardPanelRequest
	body := `{"apiVersion":"v3","resourceLabels":{"Unselected":{"Nothing":""}," ":{" ":" "},"Boiler-1":{}}}`
	require.NoError(t, json.Unmarshal([]byte(body), &req))
	require.NotNil(t, req.ResourceLabels)
	assert.Equal(t, map[string]map[string]string{"Unselected": {"Nothing": ""}, " ": {" ": " "}, "Boiler-1": {}}, *req.ResourceLabels)
}

func TestUpdateMetricsDashboardLayoutRequest_IsAValidator(t *testing.T) {
	_, ok := any(&UpdateMetricsDashboardLayoutRequest{}).(interface{ Validate() error })
	assert.True(t, ok, "UpdateMetricsDashboardLayoutRequest needs Validate, as its siblings")
	_, ok = any(&UpdateMetricsDashboardLayoutRequest{}).(json.Unmarshaler)
	assert.True(t, ok, "UpdateMetricsDashboardLayoutRequest needs UnmarshalJSON, as its siblings")
}

func TestUpdateMetricsDashboardLayoutRequest_NeedsApiVersion(t *testing.T) {
	err := json.Unmarshal([]byte(`{"layouts":{"a1":{"x":0,"y":0,"w":6,"h":4}}}`), &UpdateMetricsDashboardLayoutRequest{})
	require.Error(t, err)
	assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
}

func TestUpdateMetricsDashboardLayoutRequest_NeedsALayout(t *testing.T) {
	for _, body := range []string{
		`{"apiVersion":"v3","layouts":{}}`,
		`{"apiVersion":"v3"}`,
		`{"apiVersion":"v3","layouts":null}`,
	} {
		err := json.Unmarshal([]byte(body), &UpdateMetricsDashboardLayoutRequest{})
		require.Error(t, err, body)
		assert.Equal(t, errors.KindContractInvalid, errors.Kind(err), body)
		assert.Equal(t, "the update sets no layout", err.Error(), body)
	}
}

func TestUpdateMetricsDashboardLayoutRequest_RefusesALayoutOffTheGrid(t *testing.T) {
	tests := []struct {
		name   string
		layout string
		want   string
	}{
		{"past the right edge", `{"x":10,"y":0,"w":6,"h":4}`, "panel a1 -> layout {X:10 Y:0 W:6 H:4} is outside the 12-column grid"},
		{"no width", `{"x":0,"y":0,"w":0,"h":4}`, "panel a1 -> layout {X:0 Y:0 W:0 H:4} is outside the 12-column grid"},
		{"no height", `{"x":0,"y":0,"w":6,"h":0}`, "panel a1 -> layout {X:0 Y:0 W:6 H:0} is outside the 12-column grid"},
		{"above the top", `{"x":0,"y":-1,"w":6,"h":4}`, "panel a1 -> layout {X:0 Y:-1 W:6 H:4} is outside the 12-column grid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"apiVersion":"v3","layouts":{"a1":` + tt.layout + `,"b7":{"x":0,"y":0,"w":6,"h":4}}}`
			err := json.Unmarshal([]byte(body), &UpdateMetricsDashboardLayoutRequest{})
			require.Error(t, err)
			assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
			assert.Equal(t, tt.want, err.Error())
		})
	}
}

func TestUpdateMetricsDashboardLayoutRequest_Accepts(t *testing.T) {
	var req UpdateMetricsDashboardLayoutRequest
	body := `{"apiVersion":"v3","layouts":{"a1":{"x":0,"y":0,"w":6,"h":4},"b7":{"x":6,"y":0,"w":6,"h":4},
		"c3":{"x":0,"y":0,"w":0,"h":0},"d4":{"x":0,"y":0,"w":12,"h":2}}}`
	require.NoError(t, json.Unmarshal([]byte(body), &req))
	assert.Equal(t, map[string]dtos.MetricsDashboardLayout{
		"a1": {X: 0, Y: 0, W: 6, H: 4},
		"b7": {X: 6, Y: 0, W: 6, H: 4},
		"c3": {},
		"d4": {X: 0, Y: 0, W: 12, H: 2},
	}, req.Layouts, "a zero layout and overlapping layouts are accepted")
}

func TestUpdateMetricsDashboardLayoutRequest_ReportsTheFirstPanelIdOffTheGrid(t *testing.T) {
	body := `{"apiVersion":"v3","layouts":{"c":{"x":11,"y":0,"w":6,"h":4},"a":{"x":10,"y":0,"w":6,"h":4},"b":{"x":0,"y":0,"w":6,"h":4}}}`
	for range 20 {
		err := json.Unmarshal([]byte(body), &UpdateMetricsDashboardLayoutRequest{})
		require.Error(t, err)
		assert.Equal(t, "panel a -> layout {X:10 Y:0 W:6 H:4} is outside the 12-column grid", err.Error())
	}
}

func TestUpdateMetricsDashboardPanelRequest_RangeSetsAndClears(t *testing.T) {
	var set UpdateMetricsDashboardPanelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"apiVersion":"v3","range":{"last":"24h"}}`), &set))
	require.NotNil(t, set.Range)
	assert.Equal(t, "24h", set.Range.Last)

	var cleared UpdateMetricsDashboardPanelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"apiVersion":"v3","range":{}}`), &cleared))
	require.NotNil(t, cleared.Range, "{} clears, it is not absent")
	assert.Equal(t, dtos.MetricsDashboardRange{}, *cleared.Range)
	out, err := json.Marshal(cleared)
	require.NoError(t, err)
	assert.Contains(t, string(out), `"range":{}`)

	var untouched UpdateMetricsDashboardPanelRequest
	require.NoError(t, json.Unmarshal([]byte(`{"apiVersion":"v3","title":"t"}`), &untouched))
	assert.Nil(t, untouched.Range)
	out, err = json.Marshal(untouched)
	require.NoError(t, err)
	assert.NotContains(t, string(out), `"range"`)
}

func TestUpdateMetricsDashboardPanelRequest_RangeTexts(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"last malformed", `{"apiVersion":"v3","range":{"last":"90x"}}`,
			"range last 90x is not a whole number of s, m, h or d, such as 5m or 7d"},
		{"start without end beside a valid layout", `{"apiVersion":"v3","layout":{"x":0,"y":0,"w":6,"h":4},"range":{"start":1000}}`,
			"range needs both start and end"},
		{"start after end", `{"apiVersion":"v3","range":{"start":2000,"end":1000}}`, "range start must be before end"},
		{"last and a window", `{"apiVersion":"v3","range":{"last":"1h","start":1000,"end":2000}}`,
			"range needs either last or start and end"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := json.Unmarshal([]byte(tt.body), &UpdateMetricsDashboardPanelRequest{})
			require.Error(t, err)
			assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
			assert.Equal(t, tt.want, err.Error())
		})
	}
}

func TestAddMetricsDashboardPanelRequest_Texts(t *testing.T) {
	tests := []struct {
		name, panel, want string
	}{
		{"no title", `{"chartType":"line","select":[{"tag":"hs4:t"}]}`, "panel title is required"},
		{"no chartType", `{"title":"T","select":[{"tag":"hs4:t"}]}`, "panel T needs a chartType"},
		{"no select", `{"title":"T","chartType":"line"}`, "panel T needs at least one selector"},
		{"bad selector", `{"title":"T","chartType":"line","select":[{"deviceName":"d"}]}`, "selector 1 of panel T needs a resourceName or a tag"},
		{"bad range", `{"title":"T","chartType":"line","select":[{"tag":"hs4:t"}],"range":{"start":1000}}`, "panel T -> range needs both start and end"},
		{"layout off the grid", `{"title":"T","chartType":"line","select":[{"tag":"hs4:t"}],"layout":{"w":13}}`,
			`panel T -> layout {"w":13} is outside the 12-column grid`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := json.Unmarshal([]byte(`{"apiVersion":"v3","panel":`+tt.panel+`}`), &AddMetricsDashboardPanelRequest{})
			require.Error(t, err)
			assert.Equal(t, errors.KindContractInvalid, errors.Kind(err))
			assert.Equal(t, tt.want, err.Error())
		})
	}
}
