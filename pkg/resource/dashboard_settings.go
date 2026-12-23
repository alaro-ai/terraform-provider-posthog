package resource

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/posthog/terraform-provider/pkg/httpclient"
	"github.com/posthog/terraform-provider/pkg/resource/core"
)

func dashboardObjectAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		Computed:            true,
		CustomType:          core.NormalizedJSONType{},
		MarkdownDescription: description,
		Validators:          []validator.String{dashboardObjectValidator{}},
	}
}

type dashboardObjectValidator struct{}

func (dashboardObjectValidator) Description(context.Context) string { return "Expected a JSON object." }
func (v dashboardObjectValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}
func (v dashboardObjectValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if !core.IsKnown(req.ConfigValue) {
		return
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal([]byte(req.ConfigValue.ValueString()), &obj) != nil || obj == nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid dashboard settings", v.Description(ctx))
	}
}

// ApplyConfig uses configuration rather than prior computed values. Omitted
// settings must never overwrite settings changed in the PostHog UI.
func (o *DashboardLayoutOps) ApplyConfig(_ context.Context, config DashboardLayoutTFModel, _ *DashboardLayoutTFModel, req *httpclient.DashboardLayoutPatchRequest) diag.Diagnostics {
	if core.IsKnown(config.GroupDisplay) {
		req.GroupDisplay = config.GroupDisplay.ValueStringPointer()
	}
	if core.IsKnown(config.GroupsJSON) {
		req.Groups = json.RawMessage(config.GroupsJSON.ValueString())
	}
	if core.IsKnown(config.FiltersJSON) {
		req.Filters = json.RawMessage(config.FiltersJSON.ValueString())
	}
	return nil
}

func dashboardObjectState(raw json.RawMessage) core.NormalizedJSON {
	if len(raw) == 0 || string(raw) == "null" {
		return core.NewNormalizedJSONValue("{}")
	}
	// Imports lack a prior value for semantic comparison. Match jsonencode's
	// compact, sorted object keys without rounding large numeric filter IDs.
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var object map[string]any
	if decoder.Decode(&object) == nil {
		if canonical, err := json.Marshal(object); err == nil {
			return core.NewNormalizedJSONValue(string(canonical))
		}
	}
	return core.NewNormalizedJSONValue(string(raw))
}

func (model *DashboardLayoutTFModel) readSettings(resp httpclient.DashboardLayoutResponse) {
	model.GroupDisplay = types.StringPointerValue(resp.Customization.GroupDisplay)
	model.GroupsJSON = dashboardObjectState(resp.Customization.Groups)
	// The effective filters can include viewer-specific overrides.
	filters := resp.PersistedFilters
	if len(filters) == 0 {
		filters = resp.Filters
	}
	model.FiltersJSON = dashboardObjectState(filters)
}
