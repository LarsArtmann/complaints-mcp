# Domain Language

A shared language for `complaints-mcp`, used the same way by the owner, the agents and the code.

## Glossary

| Term       | Definition                                                                                     | Context                                           |
| ---------- | ---------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| Complaint  | One record of missing, wrong or unclear information that blocked or slowed down a task         | The only entity                                   |
| Inbox      | Every stored complaint; the open ones await triage                                             | `list_complaints`, `complaints-mcp list`          |
| Owner      | The person who reads the inbox and fixes the causes                                            | Decides every resolution                          |
| Agent      | An AI assistant that files complaints, named by its label                                      | `crush`, `claude-code`, or `unknown` when unnamed |
| Project    | The repository a complaint belongs to, labelled `owner/repo`                                   | Detected from the working directory               |
| Task       | What the agent was doing when the problem hit                                                  | Required text                                     |
| Problem    | The missing, wrong or unclear information, in one or two sentences                             | Required text; the folding key                    |
| Detail     | Context that helps reproduce the problem                                                       | Optional                                          |
| Suggestion | The information or change that would have prevented the problem                                | Optional                                          |
| Source     | Where the problem lives: a file path, a document name or a URL                                 | Optional                                          |
| Severity   | How much the problem blocked the task: `low`, `medium`, `high`, `critical`                     | Defaults to `medium`                              |
| Occurrence | One report of a problem; the count is stored on the complaint                                  | Raised by folding                                 |
| Folding    | Merging a repeated report into the open complaint with the same normalized problem and project | Never merges into a closed complaint              |
| Triage     | The owner working through the open complaints, one decision each                               | The `triage` prompt                               |
| Decision   | Closing an open complaint as `resolved` or `rejected`, with a note and the decider             | `resolve_complaint`                               |
| Resolution | The note that states what was done or why the complaint is rejected                            | Required for a decision                           |

## Complaint lifecycle

```
open --resolved--> resolved
open --rejected--> rejected
```

A complaint starts `open`. Both closing states are final; the same problem filed again opens a new complaint.

## Commands

| Command | Definition                                                        |
| ------- | ----------------------------------------------------------------- |
| File    | Store a new complaint, or fold the report into the open duplicate |
| List    | Return matching complaints, newest first, limited                 |
| Get     | Return one complaint by id                                        |
| Resolve | Apply a decision to an open complaint                             |
