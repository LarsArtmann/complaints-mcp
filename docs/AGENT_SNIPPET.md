# Agent snippet for AGENTS.md

Paste the block below into the `AGENTS.md` of the project whose documentation your agents work with, so every session knows when and how to file a complaint. complaints-mcp detects the project from the directory the server runs in: register it from that workspace, for example `mcp add complaints --command complaints-mcp --args serve --env COMPLAINTS_MCP_AGENT <agent>`, and the label comes from the git remote as `owner/repo`. When the working directory is not the project, pass the `project` argument (for example `owner/repo`) to `file_complaint`.

```md
## Filing complaints with complaints-mcp

When to file: missing, wrong or unclear information in THIS repository blocked or slowed your task, so you were blocked, took a wrong turn or had to guess.

When not to file: code bugs, feature wishes, or anything outside this repository. Those belong to the issue tracker, not the complaint inbox.

File one complaint per problem with file_complaint:

- task: what you were doing, in one line.
- problem: the missing, wrong or unclear information, in one or two sentences, naming the file or document.
- suggestion: the information or change that would have prevented the problem.
- source: the file path, document name or URL where the problem lives.
- severity, by how much it blocked you:
  - low: minor inconvenience, obvious workaround.
  - medium: notable detour or repeated guesswork.
  - high: blocked task without a workable path forward.
  - critical: complete stall caused by the missing information.

Do not file twice for the same problem. Filing the same problem again folds into the open complaint and raises its occurrence count, so do not rephrase to dodge the fold.

Never put secrets or long code excerpts in a complaint.

Limits from the tool schema: task 500, problem 2000, suggestion 2000, detail 2000 and source 200 characters. Severity defaults to medium.
```

The owner triages the inbox between tasks: with the `/complaints:triage` prompt, which walks through the open complaints one at a time and records each decision, or from the terminal with `complaints-mcp list --status open` and `complaints-mcp resolve <id> --status resolved --note "..."`.
