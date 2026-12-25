package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cepidalim-epam/terraform-provider-codemie/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestConfiguredListsInResourceRequests(t *testing.T) {
	ctx := context.Background()
	empty := types.ListValueMust(types.StringType, nil)
	populated := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("GENERAL_PURPOSE_SUBAGENT")})
	for _, test := range []struct {
		name                string
		configured, planned types.List
		want                string
	}{
		{"omit value carried forward from state", types.ListNull(types.StringType), populated, ""},
		{"send explicit empty list", empty, empty, `[]`},
		{"send resolved populated list", types.ListUnknown(types.StringType), populated, `["GENERAL_PURPOSE_SUBAGENT"]`},
	} {
		t.Run(test.name, func(t *testing.T) {
			assertFields := func(request any, err error, keys ...string) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				body, err := json.Marshal(request)
				if err != nil {
					t.Fatal(err)
				}
				var fields map[string]json.RawMessage
				if err := json.Unmarshal(body, &fields); err != nil {
					t.Fatal(err)
				}
				for _, key := range keys {
					if got := string(fields[key]); got != test.want {
						t.Errorf("%T %s = %q, want %q (empty means omitted)", request, key, got, test.want)
					}
				}
			}
			assistant := func(value types.List) *assistantModel {
				return &assistantModel{ConversationStarters: value, AssistantIDs: value, EnabledBuiltinSubagents: value, SkillIDs: value, Categories: value, DisabledContextTools: value}
			}
			skill := func(value types.List) *skillModel {
				return &skillModel{Categories: value, EnabledBuiltinSubagents: value}
			}
			assistantRequest, err := assistant(test.planned).request(ctx, assistant(test.configured))
			assertFields(assistantRequest, err, "conversation_starters", "assistant_ids", "enabled_builtin_subagents", "skill_ids", "categories", "disabled_context_tools")
			skillCreate, err := skill(test.planned).createRequest(ctx, skill(test.configured))
			assertFields(skillCreate, err, "categories", "enabled_builtin_subagents")
			skillUpdate, err := skill(test.planned).updateRequest(ctx, skill(test.configured))
			assertFields(skillUpdate, err, "categories", "enabled_builtin_subagents")
		})
	}
}

func TestAssistantRequestFieldPresence(t *testing.T) {
	ctx := context.Background()
	var remote client.Assistant
	if err := json.Unmarshal([]byte(`{
		"name":"Example", "file_attachment_enabled":false, "interactive_enabled":false,
		"hide_tool_outputs":false, "effort":"medium", "disabled_context_tools":[],
		"conversation_starters":[], "assistant_ids":[], "enabled_builtin_subagents":[], "skill_ids":[],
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
			"conversation_starters": "[]", "assistant_ids": "[]", "enabled_builtin_subagents": "[]", "skill_ids": "[]",
			"tool_permissions": `{"tool_call_policy":"ask_for_approval","allow_override":false}`,
		}},
		{name: "omit unconfigured nested policy", config: partial, want: map[string]string{
			"file_attachment_enabled": "false", "interactive_enabled": "false", "hide_tool_outputs": "false",
			"effort": `"medium"`, "disabled_context_tools": "[]", "categories": "[]",
			"conversation_starters": "[]", "assistant_ids": "[]", "enabled_builtin_subagents": "[]", "skill_ids": "[]",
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
			for _, key := range []string{"file_attachment_enabled", "interactive_enabled", "hide_tool_outputs", "effort", "disabled_context_tools", "categories", "tool_permissions", "conversation_starters", "assistant_ids", "enabled_builtin_subagents", "skill_ids"} {
				if got, want := string(fields[key]), test.want[key]; got != want {
					t.Errorf("%s = %q, want %q (empty means omitted)", key, got, want)
				}
			}
		})
	}
}
