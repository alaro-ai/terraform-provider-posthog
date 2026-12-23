package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Exercise Terraform's plan, import and refresh logic without a live project.
func TestDashboardLayoutSettings(t *testing.T) {
	var mu sync.Mutex
	tile := map[string]any{"id": 42, "insight": map[string]int{"id": 9}, "layouts": map[string]any{}}
	custom := map[string]any{}
	board := map[string]any{"id": 7, "tiles": []any{tile}, "customization": custom,
		"filters": map[string]string{"date_from": "-1d"}, "persisted_filters": map[string]any{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path != "/api/projects/123/dashboards/7/" {
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodPatch:
			var input map[string]any
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Error(err)
				http.Error(w, "invalid JSON", 400)
				return
			}
			for k, v := range input {
				switch k {
				case "groups", "group_display":
					custom[k] = v
				case "filters":
					board["persisted_filters"] = v
				case "tiles":
					for _, item := range v.([]any) {
						for field, value := range item.(map[string]any) {
							if field == "group_key" && value == "" {
								delete(tile, field)
								continue
							}
							tile[field] = value
						}
					}
				default:
					t.Errorf("unexpected setting %s", k)
				}
			}
		case http.MethodGet:
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(board); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	config := func(settings, key string) string {
		return fmt.Sprintf(`
provider "posthog" {
 host = %q
 project_id = "123"
 api_key = "test-api-key"
 organization_id = ""
}
resource "posthog_dashboard_layout" "test" {
 dashboard_id = 7
 %s
 tiles = [{ insight_id = 9, group_key = %q, layouts_json = jsonencode({sm={x=0,y=0,w=6,h=4}}) }]
}
`, server.URL, settings, key)
	}
	const addr = "posthog_dashboard_layout.test"
	tabs := config(`
 group_display="tabs"
 groups_json=jsonencode({usage={title="Usage",color="green",collapsed=false}})
 filters_json=jsonencode({date_from="-30d"})`, "usage")
	clear := config(`
 group_display="sections"
 groups_json=jsonencode({})
 filters_json=jsonencode({})`, "")
	legacy := strings.Replace(config("", ""), `group_key = "", `, "", 1)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){"posthog": providerserver.NewProtocol6WithError(New("test")())},
		Steps: []resource.TestStep{
			{Config: tabs, Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "tiles.0.group_key", "usage"),
				resource.TestCheckResourceAttr(addr, "filters_json", `{"date_from":"-30d"}`),
				resource.TestCheckResourceAttr(addr, "group_display", "tabs"))},
			{Config: tabs, PlanOnly: true},
			{ResourceName: addr, ImportState: true, ImportStateId: "123/7", ImportStateVerify: true},
			{Config: legacy, PlanOnly: true},
			{Config: config("filters_json = jsonencode([])", "usage"), PlanOnly: true, ExpectError: regexp.MustCompile("Invalid dashboard settings")},
			{Config: clear, Check: resource.TestCheckResourceAttr(addr, "tiles.0.group_key", "")},
			{Config: clear, PlanOnly: true},
		},
	})
}
