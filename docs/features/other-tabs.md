# Other Tabs & Pages

## Calendar

`frontend/src/components/calendar/CalendarView.tsx` — date-range view of sprint issues. Use this component for any calendar/date-range display in the app, never build a new one.

## Reminders

Reminder creation and management. Backend polling started in `main.go` as a background job.

## Day Track (`DayTrackPage.tsx`)

Daily planner — log what you worked on, plan ahead for the next day. "Schedule For" dropdown and all other dropdowns use the `pm-custom-dropdown` portal pattern.

Connected agents can add, update, delete and send Day Track through the MCP tools, following the same rules as this page: see [Day Track write tools notes](mcp-server.md#day-track-write-tools-notes).

**Auto-entries from YouTrack** (`backend/internal/handlers/youtrack.go`, fired from the webhook handler on every `State` field change):
- QA verification — a ticket moved into `Ready for Stage` / `Ready for PROD` / `Verified` logs a "Verified on {env}" entry (category `Testing`) for whoever moved it. `testedEnvFromState` / `logYouTrackTestedToDayTrack`.
- Dev/hotfix completion — a ticket moved **directly from To Do/Backlog/In Progress** into `Dev` / `Stage` / `PROD` / `Mobile Done` logs a "Fixed on {env}" entry (category `Development`). `devEnvFromState` / `logYouTrackDevToDayTrack`.
  - **Scoped to subsystem owners only**: the mover must have at least one subsystem assigned in Developer Config (Integrations → Developers) — `moverOwnsSubsystem()`. A developer with no subsystem (e.g. a QA-only user) never gets these entries.
  - **Bulk release sweeps never trigger this**: because the origin state must be To Do/Backlog/In Progress, the routine `Ready for Stage → Stage` / `Ready for PROD → PROD` hop (bulk-deploying already-QA-verified tickets) never matches, regardless of how many tickets move together. Only a ticket that skips the QA gate — jumping straight from backlog/active into a deployed environment — counts as a hotfix.
  - Dedup key includes the issue, target env, and the minute (`yt-dev-{issueID}-{env}-{YYYYMMDDHHMM}`) — a ticket that bounces backward and is fixed again later (even later the same day) gets its own fresh entry; only true webhook redeliveries within the same minute collapse.
  - Requires the mover to have a Velocity login (`users.name` match) — a subsystem-owning developer with no Velocity account won't get an entry either; check server logs (`DayTrack dev log SKIPPED`) to tell the two skip reasons apart.

**Moving items between the two lists** (`daytrack_moves.go`): the page never moves an item with a separate create and delete, because one half can fail and lose the item or leave it in both lists.
- `POST /api/daytrack/planned/{id}/complete` (body `entry_date`, `start_time`, `end_time`, `duration_mins`) moves a Planned & Carry Over item into Today's Log as done. Used by drag to Today's Log and roll back.
- `POST /api/daytrack/entries/{id}/carry` (body `entry_date`, `when_type`, `status`) moves an entry and its subtasks into Planned & Carry Over. Used by drag to Planned, the carry button and Carry All Unfinished.
- Both run one transaction (`CompletePlanned`, `CarryEntry` in `daytrack_repo_moves.go`, shared with the MCP tools). A ticket ref the target list already holds is dropped instead of failing the move, which is what happens when a ticket comes back from QA and is finished a second time. Plain `POST /entries` and `POST /planned` drop a taken ref the same way.

**Removing entries of deleted tickets** (`daytrack_prune.go`): on page load and on any YouTrack webhook, today's ticket entries are checked against YouTrack.
- A ticket only counts as deleted when YouTrack answers "not found" **and** its project is one the token can list. A plain 404 also comes back for a project the token can't read and for every call when the YouTrack address is wrong, so it is never enough on its own.
- Only entries for today go, and never once that day's report is in Slack. Other days and other people's sent reports keep theirs (`PruneEntriesForDeletedIssue`).
- A ticket seen to exist is remembered for 10 minutes, so page loads and preview refreshes don't ask YouTrack again on every edit. The webhook check always asks fresh, since a webhook is when a ticket may have just been deleted.

**Timezone**: everything uses the user's Day Track timezone (Slack settings, default `Asia/Kolkata`), never the server clock, which runs on UTC. That covers the YouTrack sync's entry times and day window, the YouTrack webhook entries (created, verified, fixed, rejected), the Slack scan, auto-send at 11:50 PM local, the endpoints' default date, and on the page today's date, the Now buttons and the timer (`setDayTrackTimezone` in `daytrack-helpers.ts`). The YouTrack sync that runs when the page opens waits until the timezone is known (`tzReady`), so it never runs on India's date for someone behind India. Calendar dates such as the page header go through `fmtDate("YYYY-MM-DD")`, which formats the date as written: a date has no timezone, so turning it into a moment first could show the day before.

**Repeat ticket events**: the keys that stop an automatic entry being logged twice include the day for Verified and QA Rejected (`yt-tested-ARD-5-dev-20261130`), so a re-test or a second rejection on a later day is its own entry and a repeat the same day still counts once. Fixed on DEV already includes the minute.

**Carry All Unfinished** (Planned & Carry Over header): moves every open item to the next day by changing its date (`PUT /api/daytrack/planned/{id}` takes an optional `entry_date`), saved as a "today" item for that day so it also shows in that day's report. Items the YouTrack sync tracks (`yt-inprogress-*`) stay, since the next sync puts them back on today while the ticket is in progress.

**Slack keywords**: matched as whole words ("back" is not "backend", "available" is not "unavailable"), with one typo allowed in words of 5 or more letters on purpose, for human error. That means a near word such as "bunch" can count as "lunch", and "will be back in 10" reads as back; both are accepted.

## Integrations (`IntegrationsPage.tsx`)

- **YouTrack setup**: base URL, project ID, board ID (fetched as dropdown via `api.getYouTrackBoards()`), permanent token (optional on update — backend reuses saved token if field is empty)
- **Asana setup**: PAT, workspace, project
- **Active PM Data Source**: switches the global data source between YouTrack and Asana — affects every PM feature
- **Column Hierarchy / Workflow Config**: defines column roles (`active`, `blocked`, `dev_done`, etc.) and priority tag mappings

CSS: `styles/pages/integrations.css`

## Settings

Access control management — whitelist entries, denied emails denylist. Admin-only.

## Admin

User management, role assignment.

## Reports

Deployment report builder — `frontend/src/components/deployment/` components. Lets you assemble a deployment report from completed tickets.

## Bot Config

Runtime editing of AI bot prompts stored in the `bot_configs` table. Changes take effect immediately without a redeploy.

## AI Analysis

Slack message analysis via the configured AI provider (Groq/OpenAI/Gemini).

## Slack

Slack integration management — bot token, channel selection.
