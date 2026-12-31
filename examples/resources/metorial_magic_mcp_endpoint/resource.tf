resource "metorial_magic_mcp_endpoint" "engineering" {
  name = "Engineering"

  members = [
    { magic_mcp_server_id = metorial_magic_mcp_server.github.id },
    {
      magic_mcp_server_id = metorial_magic_mcp_server.linear.id
      tool_filters        = [{ type = "tool_keys", keys = ["list_issues", "get_issue"] }]
    }
  ]

  skill_selection = {
    type            = "selected"
    skill_group_ids = [metorial_skill_group.engineering.id]
  }
}
