mock_provider "codemie" {}

variables {
  name = "Settings validation example"
}

run "accept_partial_permissions" {
  command = plan

  variables {
    file_attachment_enabled = false
    interactive_enabled     = false
    hide_tool_outputs       = false
    disabled_context_tools  = []
    effort                  = "medium"
    tool_permissions        = { allow_override = false }
  }

  assert {
    condition     = codemie_assistant.this.tool_permissions.allow_override == false
    error_message = "An explicit allow_override value of false must reach the resource plan."
  }
}

run "reject_invalid_effort" {
  command = plan

  variables {
    effort = "invalid"
  }

  expect_failures = [var.effort]
}

run "reject_invalid_tool_call_policy" {
  command = plan

  variables {
    tool_permissions = { tool_call_policy = "invalid" }
  }

  expect_failures = [var.tool_permissions]
}