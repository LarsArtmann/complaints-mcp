package delivery

// instructions introduces the server to the model. Clients that surface the
// instructions field of the initialize result show it before the first tool
// call.
const instructions = `complaints-mcp is a local inbox for feedback about missing, wrong or unclear information. ` +
	`The owner reads it between tasks and improves the named documents, so every entry should name the exact file, doc or command and say what would have helped. ` +
	`File a complaint with file_complaint when you were blocked, took a wrong turn or had to guess because information was missing or confusing. ` +
	`Before filing, call list_complaints with a query to check whether the problem is already recorded; filing the same problem twice only raises its occurrence count. ` +
	`Call get_complaint to read one entry in full. ` +
	`Closing a complaint is the owner's decision: call resolve_complaint only when the owner asks for it.`

const listComplaintsDescription = `List recorded complaints, newest first. ` +
	`The result holds one line per complaint with its id, status, severity, occurrence count, project, agent, date and problem; call get_complaint for the full text. ` +
	`Omit status to see every state; pass status=open for the triage inbox. ` +
	`Use query to find out whether a problem is already recorded before filing it again.`

const getComplaintDescription = `Read one complaint in full: task, problem, detail, suggestion, source, severity and, once it is closed, the resolution.`

const fileComplaintDescription = `Record that missing, wrong or unclear information blocked or slowed down a task. ` +
	`Write for the owner who will fix the cause: name the task, state the problem in one or two sentences, put what would have prevented it into suggestion, and name the file, doc or URL in source. ` +
	`Leave out secrets and long code excerpts. ` +
	`The same problem reported again for the same open complaint raises its occurrence count instead of creating a duplicate. ` +
	`The project is detected from the working directory when project is omitted; pass project when the working directory is not inside the project.`

const resolveComplaintDescription = `Close an open complaint with a triage decision: status=resolved when the cause was fixed, status=rejected when it will not be acted on. ` +
	`State what was done in resolution. ` +
	`Closed complaints stay readable but cannot be reopened; filing the same problem again opens a new complaint.`

const triagePromptText = `Triage the open complaints of this inbox with the owner, one at a time and newest first.
1. Call list_complaints with status=open. If none is open, say so and stop.
2. For the first complaint call get_complaint and present it in three short lines: the task, the problem and the source. Mention the suggestion and the occurrence count when present.
3. Ask for one decision: resolved when the cause is fixed, rejected when it will not be acted on, or keep open to look at it again later.
4. Record the decision with resolve_complaint. State in resolution what was done or why the complaint is rejected.
5. Continue with the next complaint until the owner says stop, then summarize how many were resolved, rejected and kept open.`
