// Copyright (C) 2026 IOTech Ltd

package requests

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/IOTechSystems/go-mod-central-ext/v4/pkg/common"
	"github.com/IOTechSystems/go-mod-central-ext/v4/pkg/dtos"

	edgexCommon "github.com/edgexfoundry/go-mod-core-contracts/v4/common"
	dtoCommon "github.com/edgexfoundry/go-mod-core-contracts/v4/dtos/common"
	"github.com/edgexfoundry/go-mod-core-contracts/v4/errors"
)

// AddMetricsDashboardRequest defines the Request Content for POST MetricsDashboard
type AddMetricsDashboardRequest struct {
	dtoCommon.BaseRequest `json:",inline"`
	Dashboard             dtos.MetricsDashboard `json:"dashboard"`
}

// Validate satisfies the Validator interface. It checks the dashboard as sent, a missing range read as the default;
// central-ui checks it again once it fills ids, the range and the layouts.
func (a *AddMetricsDashboardRequest) Validate() error {
	if err := edgexCommon.Validate(a); err != nil {
		return err
	}
	d := a.Dashboard
	if d.Range == (dtos.MetricsDashboardRange{}) {
		d.Range = dtos.MetricsDashboardRange{Last: common.DefaultMetricsDashboardRangeLast}
	}
	d.Panels = slices.Clone(d.Panels)
	return d.Validate()
}

// UnmarshalJSON implements the Unmarshaler interface for the AddMetricsDashboardRequest type
func (a *AddMetricsDashboardRequest) UnmarshalJSON(b []byte) error {
	var alias struct {
		dtoCommon.BaseRequest
		Dashboard dtos.MetricsDashboard
	}
	if err := json.Unmarshal(b, &alias); err != nil {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "Failed to unmarshal request body as JSON.", err)
	}
	*a = AddMetricsDashboardRequest(alias)
	return a.Validate()
}

// UpdateMetricsDashboardRequest defines the Request Content for PATCH MetricsDashboard; only the fields set are changed.
// Validate checks each field set on its own; rules across the dashboard are central-ui's, on the dashboard it stores.
type UpdateMetricsDashboardRequest struct {
	dtoCommon.BaseRequest `json:",inline"`
	Name                  *string                     `json:"name,omitempty"`
	Description           *string                     `json:"description,omitempty"`
	Range                 *dtos.MetricsDashboardRange `json:"range,omitempty"`
	Pinned                *bool                       `json:"pinned,omitempty"`
}

// Validate satisfies the Validator interface
func (u *UpdateMetricsDashboardRequest) Validate() error {
	if err := edgexCommon.Validate(u); err != nil {
		return err
	}
	if u.Name == nil && u.Description == nil && u.Range == nil && u.Pinned == nil {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "the update sets none of name, description, range and pinned", nil)
	}
	if u.Name != nil && strings.TrimSpace(*u.Name) == "" {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "dashboard name is required", nil)
	}
	if u.Range != nil {
		return u.Range.Validate()
	}
	return nil
}

// UnmarshalJSON implements the Unmarshaler interface for the UpdateMetricsDashboardRequest type
func (u *UpdateMetricsDashboardRequest) UnmarshalJSON(b []byte) error {
	var alias struct {
		dtoCommon.BaseRequest
		Name        *string
		Description *string
		Range       *dtos.MetricsDashboardRange
		Pinned      *bool
	}
	if err := json.Unmarshal(b, &alias); err != nil {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "Failed to unmarshal request body as JSON.", err)
	}
	*u = UpdateMetricsDashboardRequest(alias)
	return u.Validate()
}

// AddMetricsDashboardPanelRequest defines the Request Content for POST MetricsDashboardPanel; central-ui assigns the panel id.
// Validate checks the panel on its own; rules across the dashboard are central-ui's, on the dashboard it stores. Each
// layout value is optional: without W or H central-ui takes the chart type's, and without both X and Y it picks the
// first free cell; it refuses X or Y alone.
type AddMetricsDashboardPanelRequest struct {
	dtoCommon.BaseRequest `json:",inline"`
	Panel                 dtos.MetricsDashboardPanelInput `json:"panel"`
}

// Validate satisfies the Validator interface
func (a *AddMetricsDashboardPanelRequest) Validate() error {
	if err := edgexCommon.Validate(a); err != nil {
		return err
	}
	return a.Panel.Validate()
}

// UnmarshalJSON implements the Unmarshaler interface for the AddMetricsDashboardPanelRequest type
func (a *AddMetricsDashboardPanelRequest) UnmarshalJSON(b []byte) error {
	var alias struct {
		dtoCommon.BaseRequest
		Panel dtos.MetricsDashboardPanelInput
	}
	if err := json.Unmarshal(b, &alias); err != nil {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "Failed to unmarshal request body as JSON.", err)
	}
	*a = AddMetricsDashboardPanelRequest(alias)
	return a.Validate()
}

// UpdateMetricsDashboardPanelRequest defines the Request Content for PATCH MetricsDashboardPanel; only the fields set are
// changed, and a set Select replaces the panel's whole list. Validate checks each field set on its own. A set
// ValueMapping, RightAxisUnits or ResourceLabels replaces the panel's whole value, {} and [] clearing it; none is checked.
// Each Layout value is optional too: one not sent keeps its stored value, except that X moves left to 12 - W when W is
// sent without X and does not fit at the stored X. A Layout without values counts as not set.
// A set Range is checked as the dashboard's range, and {} makes the panel follow its dashboard's range again.
type UpdateMetricsDashboardPanelRequest struct {
	dtoCommon.BaseRequest `json:",inline"`
	Title                 *string                           `json:"title,omitempty"`
	ChartType             *string                           `json:"chartType,omitempty"`
	Select                *[]dtos.MetricsDashboardSelector  `json:"select,omitempty"`
	Layout                *dtos.MetricsDashboardLayoutInput `json:"layout,omitempty"`
	ValueMapping          *map[string]map[string]string     `json:"valueMapping,omitempty"`
	RightAxisUnits        *[]string                         `json:"rightAxisUnits,omitempty"`
	ResourceLabels        *map[string]map[string]string     `json:"resourceLabels,omitempty"`
	Range                 *dtos.MetricsDashboardRange       `json:"range,omitempty"`
}

// Validate satisfies the Validator interface
func (u *UpdateMetricsDashboardPanelRequest) Validate() error {
	if err := edgexCommon.Validate(u); err != nil {
		return err
	}
	noLayout := u.Layout == nil || *u.Layout == (dtos.MetricsDashboardLayoutInput{})
	if u.Title == nil && u.ChartType == nil && u.Select == nil && noLayout && u.ValueMapping == nil && u.RightAxisUnits == nil &&
		u.ResourceLabels == nil && u.Range == nil {
		return errors.NewCommonEdgeX(errors.KindContractInvalid,
			"the update sets none of title, chartType, select, layout, valueMapping, rightAxisUnits, resourceLabels and range", nil)
	}
	if u.Title != nil && strings.TrimSpace(*u.Title) == "" {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "panel title is required", nil)
	}
	if u.ChartType != nil && strings.TrimSpace(*u.ChartType) == "" {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "panel chartType is required", nil)
	}
	if u.Select != nil {
		if err := dtos.ValidateMetricsDashboardSelect(*u.Select); err != nil {
			return err
		}
	}
	if u.Layout != nil {
		if err := u.Layout.Validate(); err != nil {
			return err
		}
	}
	if u.Range != nil && *u.Range != (dtos.MetricsDashboardRange{}) {
		return u.Range.Validate()
	}
	return nil
}

// UnmarshalJSON implements the Unmarshaler interface for the UpdateMetricsDashboardPanelRequest type
func (u *UpdateMetricsDashboardPanelRequest) UnmarshalJSON(b []byte) error {
	var alias struct {
		dtoCommon.BaseRequest
		Title          *string
		ChartType      *string
		Select         *[]dtos.MetricsDashboardSelector
		Layout         *dtos.MetricsDashboardLayoutInput
		ValueMapping   *map[string]map[string]string
		RightAxisUnits *[]string
		ResourceLabels *map[string]map[string]string
		Range          *dtos.MetricsDashboardRange
	}
	if err := json.Unmarshal(b, &alias); err != nil {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "Failed to unmarshal request body as JSON.", err)
	}
	*u = UpdateMetricsDashboardPanelRequest(alias)
	return u.Validate()
}

// UpdateMetricsDashboardLayoutRequest defines the Request Content for PATCH MetricsDashboard layout: the new layout of
// each panel it names, keyed by panel id. Panels it does not name keep their layout; central-ui skips a panel id the
// dashboard does not hold. Validate checks each layout on its own, so layouts may overlap, in panel id order so the
// same body always reports the same panel.
type UpdateMetricsDashboardLayoutRequest struct {
	dtoCommon.BaseRequest `json:",inline"`
	Layouts               map[string]dtos.MetricsDashboardLayout `json:"layouts"`
}

// Validate satisfies the Validator interface
func (u *UpdateMetricsDashboardLayoutRequest) Validate() error {
	if err := edgexCommon.Validate(u); err != nil {
		return err
	}
	if len(u.Layouts) == 0 {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "the update sets no layout", nil)
	}
	for _, id := range slices.Sorted(maps.Keys(u.Layouts)) {
		if err := u.Layouts[id].Validate(); err != nil {
			return errors.NewCommonEdgeX(errors.KindContractInvalid, fmt.Sprintf("panel %s", id), err)
		}
	}
	return nil
}

// UnmarshalJSON implements the Unmarshaler interface for the UpdateMetricsDashboardLayoutRequest type
func (u *UpdateMetricsDashboardLayoutRequest) UnmarshalJSON(b []byte) error {
	var alias struct {
		dtoCommon.BaseRequest
		Layouts map[string]dtos.MetricsDashboardLayout
	}
	if err := json.Unmarshal(b, &alias); err != nil {
		return errors.NewCommonEdgeX(errors.KindContractInvalid, "Failed to unmarshal request body as JSON.", err)
	}
	*u = UpdateMetricsDashboardLayoutRequest(alias)
	return u.Validate()
}
