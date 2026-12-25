package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cepidalim-epam/terraform-provider-codemie/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAssistantRequestFieldPresence(t *testing.T) {
	ctx := context.Background()
	var remote client.Assistant
	if err := json.Unmarshal([]byte(`{
		"name":"Example", "file_attachment_enabled":false, "interactive_enabled":false,
		"hide_tool_outputs":false, "effort":"medium", "disabled_context_tools":[],
		"categories":[], "tool_permissions":{"tool_call_policy":"ask_for_approval","allow_override":false}
	}`), &remote); err != nil {
		t.Fatal(err)
	}
	var planned assistantModel
	if err := planned.hydrate(ctx, &remote); err != nil {
		t.Fatal(err)
	}
	if !planned.FileAttachmentEnabled.Equal(types.BoolValue(false)) ||
		!planned.InteractiveEnabled.Equal(types.BoolValue(false)) ||
		!planned.HideToolOutputs.Equal(types.BoolValue(false)) ||
		!planned.Effort.Equal(types.StringValue("medium")) || planned.ToolPermissions.IsNull() ||
		planned.DisabledContextTools.IsNull() || planned.Categories.IsNull() {
		t.Fatal("API response was not hydrated into known attribute values")
	}
	partial := planned
	attrs := partial.ToolPermissions.Attributes()
	attrs["tool_call_policy"] = types.StringNull()
	partial.ToolPermissions = types.ObjectValueMust(partial.ToolPermissions.AttributeTypes(ctx), attrs)
	for _, test := range []struct {
		name   string
		config assistantModel
		want   map[string]string
	}{
		{name: "omit unconfigured fields even when present in plan"},
		{name: "send false and empty lists", config: planned, want: map[string]string{
			"file_attachment_enabled": "false", "interactive_enabled": "false", "hide_tool_outputs": "false",
			"effort": `"medium"`, "disabled_context_tools": "[]", "categories": "[]",
			"tool_permissions": `{"tool_call_policy":"ask_for_approval","allow_override":false}`,
		}},
		{name: "omit unconfigured nested policy", config: partial, want: map[string]string{
			"file_attachment_enabled": "false", "interactive_enabled": "false", "hide_tool_outputs": "false",
			"effort": `"medium"`, "disabled_context_tools": "[]", "categories": "[]",
			"tool_permissions": `{"allow_override":false}`,
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			request, err := planned.request(ctx, &test.config)
			if err != nil {
				t.Fatal(err)
			}
			payload, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(payload, &fields); err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"file_attachment_enabled", "interactive_enabled", "hide_tool_outputs", "effort", "disabled_context_tools", "categories", "tool_permissions"} {
				if got, want := string(fields[key]), test.want[key]; got != want {
					t.Errorf("%s = %q, want %q (empty means omitted)", key, got, want)
				}
			}
		})
	}
}
