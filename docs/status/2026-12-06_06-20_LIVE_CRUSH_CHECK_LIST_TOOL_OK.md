# Status 2026-12-06 06:20: second live Crush check passes for the listing tool

Scope: one check, run on 2026-12-06 at 06:05 CET in a scratch project (`/tmp/cm_live`, git initialized, a `.crushrc` that registers the server with its own data directory). Crush v0.104.0 on `zai/glm-5.4`. Server binary: the released v0.2.1 from `~/go/bin`.

## Result

- `crush run "Call the MCP tool list_complaints once with no filters and reply with only the raw text it returns."` printed the tool's text verbatim: `Showing 1 of 1 matching complaints, newest first. Read one in full with get_complaint <id>.` and the one stored line (id, `open`, `medium`, `x1`, `owner/repo`).
- The verbose log shows `Hook completed event=PreToolUse tool=mcp_complaints_list_complaints`, so the tool name on v0.104.0 is `mcp_complaints_<tool>` with single underscores, as the README says.
- The run needed about four minutes; two earlier attempts with a 170 second limit were killed while the model was still answering. The tool call itself had been issued each time.

## Not verified

- The `/complaints:triage` prompt: `crush run` cannot invoke an MCP prompt (`--prompt` accepts only the built-in coder, task, plan, summary, title and initialize prompts). It needs an interactive Crush session.
- The tool names on Crush v0.105 (`mcp__complaints__<tool>`): v0.104.0 is installed on this machine.

## f) Next tasks

Nothing new. The open items are in `TODO_LIST.md`.
