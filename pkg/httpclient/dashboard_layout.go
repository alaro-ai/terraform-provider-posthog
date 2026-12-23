package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
)

type DashboardTileInsight struct {
	ID int64 `json:"id"`
}

type DashboardTileText struct {
	ID   int64  `json:"id"`
	Body string `json:"body"`
}

type DashboardTile struct {
	GroupKey        *string                `json:"group_key,omitempty"`
	ID              int64                  `json:"id"`
	Insight         *DashboardTileInsight  `json:"insight,omitempty"`
	Text            *DashboardTileText     `json:"text,omitempty"`
	Layouts         map[string]interface{} `json:"layouts"`
	Color           *string                `json:"color,omitempty"`
	ShowDescription *bool                  `json:"show_description,omitempty"`
	Deleted         *bool                  `json:"deleted,omitempty"`
}

type DashboardLayoutResponse struct {
	Customization struct {
		GroupDisplay *string         `json:"group_display"`
		Groups       json.RawMessage `json:"groups"`
	} `json:"customization"`
	Filters          json.RawMessage `json:"filters"`
	PersistedFilters json.RawMessage `json:"persisted_filters"`
	ID               int64           `json:"id"`
	Tiles            []DashboardTile `json:"tiles"`
}

type DashboardTileTextPatch struct {
	Body string `json:"body"`
}

type DashboardTilePatchItem struct {
	GroupKey             *string                 `json:"group_key,omitempty"`
	ID                   int64                   `json:"id,omitempty"`
	Deleted              *bool                   `json:"deleted,omitempty"`
	Color                *string                 `json:"color,omitempty"`
	Layouts              *map[string]interface{} `json:"layouts,omitempty"`
	Text                 *DashboardTileTextPatch `json:"text,omitempty"`
	ShowDescription      *bool                   `json:"-"`
	ClearShowDescription bool                    `json:"-"`
}

type DashboardLayoutPatchRequest struct {
	GroupDisplay *string                  `json:"group_display,omitempty"`
	Groups       json.RawMessage          `json:"groups,omitempty"`
	Filters      json.RawMessage          `json:"filters,omitempty"`
	Tiles        []DashboardTilePatchItem `json:"tiles,omitempty"`
}

func (i DashboardTilePatchItem) MarshalJSON() ([]byte, error) {
	type dashboardTilePatchItemAlias struct {
		GroupKey        *string                 `json:"group_key,omitempty"`
		ID              int64                   `json:"id,omitempty"`
		Deleted         *bool                   `json:"deleted,omitempty"`
		Color           *string                 `json:"color,omitempty"`
		Layouts         *map[string]interface{} `json:"layouts,omitempty"`
		Text            *DashboardTileTextPatch `json:"text,omitempty"`
		ShowDescription *bool                   `json:"show_description,omitempty"`
	}

	payload := dashboardTilePatchItemAlias{
		GroupKey:        i.GroupKey,
		ID:              i.ID,
		Deleted:         i.Deleted,
		Color:           i.Color,
		Layouts:         i.Layouts,
		Text:            i.Text,
		ShowDescription: i.ShowDescription,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	if !i.ClearShowDescription {
		return data, nil
	}

	var object map[string]any
	if err := json.Unmarshal(data, &object); err != nil {
		return nil, err
	}
	object["show_description"] = nil
	return json.Marshal(object)
}

// GetDashboardLayout fetches the tile layout for a specific dashboard.
func (c *PosthogClient) GetDashboardLayout(ctx context.Context, projectID, dashboardID string) (DashboardLayoutResponse, HTTPStatusCode, error) {
	path := fmt.Sprintf("/api/projects/%s/dashboards/%s/", projectID, dashboardID)
	return doGet[DashboardLayoutResponse](c, ctx, path)
}

// UpdateDashboardLayout applies a partial update to the tile layout of a specific dashboard.
// Only the tiles listed in the request are modified; unmanaged tiles are left untouched.
func (c *PosthogClient) UpdateDashboardLayout(ctx context.Context, projectID, dashboardID string, input DashboardLayoutPatchRequest) (DashboardLayoutResponse, HTTPStatusCode, error) {
	path := fmt.Sprintf("/api/projects/%s/dashboards/%s/", projectID, dashboardID)
	return doPatch[DashboardLayoutResponse](c, ctx, path, input)
}
