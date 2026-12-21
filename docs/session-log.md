# Session Log

Brief, dated record of what was worked on per day, in the `Velocity: <summary>` format — for quickly answering "what did we do today/recently." Append a new dated entry each session; don't rewrite history. This is a human-readable activity log, separate from the auto-generated `CHANGELOG.md` (commit-driven; hand-polish wording per the Changelog rule, never delete entries).

### 2026-09-30
- Velocity: Sprint Dashboard widget grid (built, then reverted per correction)
- Velocity: Navbar stat chip restyle + glow dot animation
- Velocity: Eye Tracking navbar experiment (built, then reverted per request)
- Velocity: fix Slack `msg_too_long` crash on long Day Track reports
- Velocity: Day Track category emojis, pre-assigned for built-in categories
- Velocity: Day Track custom category emoji picker, curated safe allow-list
- Velocity: Day Track Copy/Summary now shows the exact Slack-posted text
- Velocity: remove Day Track Export CSV button
- Velocity: Copy DayTrack instant "Copied!" chip animation (framer-motion), themed flash color
- Velocity: fix emoji picker closing on its own scrollbar (scroll-bubble bug)
- Velocity: split DayTrackPage.tsx into helpers + shared components (file-size fix)

### 2026-10-01
- Velocity: remove navbar chip sliding progress bars
- Velocity: instant Slack send MCP tool (`send_slack_message_now`), bypasses the review queue
- Velocity: delete Slack message MCP tool (`delete_slack_message`), Velocity's own messages only
- Velocity: instant sends now show up in Update Reminders Claude Queue (KPI, Recent list, Delete from Slack)
- Velocity: Slack Markdown tables now render as real bordered tables instead of raw pipe characters
- Velocity: long Slack messages split across multiple messages instead of being truncated
- Velocity: Slack send/queue/delete tools accept raw conversation IDs for group DMs and other unnamed destinations


### 2026-10-12
- Velocity: Slack bot conversation memory, replays the thread / recent DM from Slack and explains messages sent through Claude (`slack_bot_context.go`)
- Velocity: team knowledge base backend, file extraction (md/pdf/docx/pptx/xlsx/csv/json/html/txt), heading-aware chunking, Gemini embeddings + pgvector, hybrid search with calibrated cutoff, per-document visibility (`services/kb/`)
- Velocity: Slack bot answers from the knowledge base, admins-only docs only for admins; `search_knowledge_base` MCP tool
- Velocity: admin Knowledge Base page (upload, notes, visibility, chunk preview, try-a-question), UAT-verified
- Velocity: ticket detail shows who created and who last updated the ticket, names in the accent colour
- Velocity: ticket detail opens instantly with a loading skeleton, no flash or layout shift when content loads
- Velocity: Sprint Pulse remembers the selected view (Live, Kanban, Priority...) after refresh
- Velocity: KPI numbers count up (shared `CountUp`), replay when a tab is opened, slowed to 2.2s
- Velocity: skeleton loaders for the top KPI cards and Delivery strip on Sprint Pulse and PM Reports
- Velocity: Slack bot understands replies to older DMs (keeps the last 6 messages, not just the last 6 hours)
- Velocity: Knowledge Base always-visible upload card (drag and drop, live upload progress, indexing status)
- Velocity: KB finds people in PDFs with glued text ("life.Sandeep"), one person per chunk
- Velocity: KB handles messy/unstructured files: Poppler PDF reader, walls of text split per person with AI summary lines (daily Groq budget), neighbouring windows in search, extraction quality warnings
- Velocity: Slack > MCP Activity shows Bot conversations and Claude actions (switch), paginated with a 10/20/30/40/100 per-page choice; standalone /mcp-activity redirects there

### 2026-10-16
- Velocity: Gantt redesigned (ReUI style): tasks grouped by status with Owner/Status columns, week/day header, hatched weekends, today line, progress bars, Today/prev/next, zoom, off-screen arrows; fixed Gantt tickets showing no state/assignee/priority

### 2026-10-26
- Velocity: PM Assistant redesigned around the 21st.dev thinking orb (pill input, ball flies into a dotted orb, green "Done", answer card unfolds); moved to `components/assistant/`
- Velocity: Dashboard Delay Analysis ticket IDs no longer run under their bars
- Velocity: Slack tools no longer carry a real channel ID as their example (a weekly report meant for Rohit's DM went to #project-managers); channel-ID sends show the channel name
- Velocity: Claude actions cards show a preview of the Slack message that was sent
- Velocity: delete_slack_message says where a message actually went when it isn't in the place named
- Velocity: fixed the stale TestGetStateIndex test (state order now covers the full DEV to PROD pipeline)

### 2026-10-27
- Velocity: Velocity can now edit and delete its own Slack DMs (DMs and split message parts were never recorded, so Claude reported "couldn't find" in Rohit's and Suryansh's DMs)
- Velocity: queued DMs store the real message timestamp and DM channel (scheduler and "Send now" read QuickSend's return values the wrong way round); one shared `sendQueuedMessage`
- Velocity: edits through Claude or Claude Queue update the stored text; `edit_slack_message` accepts a Slack link; not-found hints no longer read as "never sent"
- Velocity: Claude Queue "Delete from Slack" works for DMs; Recent cards get the users list
- Velocity: unit tests with a fake Slack (`update_reminder`) and a 5-user end-to-end MCP regression (`TestMCPSlackE2E`, opt-in, real Slack, #velocity-app + own DM only)

### 2026-10-29
- Velocity: tickets created through MCP end with a permanent "#Created by Velocity 🤖" footer (linked, blank line above); AI edits and attachment uploads keep it in place (`youtrack/velocity_footer.go`)

### 2026-10-30
- Velocity: Board top bar redesigned (clear "Board" title, labelled ticket count, no YouTrack badge, filters on the left and group/sort on the right) and a dynamic Subsystem filter with live counts and search (`components/board/BoardToolbar.tsx`)
- Velocity: Board Group by Subsystem; grouped lanes now respect Search, Assignee, Priority and Subsystem filters and the sort; board toolbar documented in `docs/features/board.md`

### 2026-11-05
- Velocity: Day Track tools for connected agents: `add_daytrack_entries` (one line per task, automatic category and time), `update_daytrack_entry`, `delete_daytrack_entry`, `send_daytrack`, `add_daytrack_category`
- Velocity: `get_daytrack` returns entry IDs, planned and in-progress items, and whether the day was posted to Slack
- Velocity: MCP server instructions tell connected agents to report finished work as `• Velocity: ...` bullets and log each one to Day Track
- Velocity: opt-in end-to-end test for the Day Track tools (`TestMCPDayTrackE2E`), real Slack in #velocity-app, fake YouTrack
- Velocity: `CLAUDE.md` shortened, full rules moved to `docs/features/frontend-rules.md`, `pm-data-rules.md`, `setup.md` and `docs/session-log.md`

### 2026-11-11
- Velocity: backend logging for every API request, MCP tool call, background job, outbound API call and database error (`internal/logging`), with request IDs, panic recovery and secret scrubbing; plan and coverage list in `docs/features/logging.md`
- Velocity: warnings and errors saved to `app_logs` (14 day retention) and readable by admins at `GET /api/admin/logs`; frontend page still to do

### 2026-11-18
- Velocity: `create_youtrack_ticket` requires testing scenarios from developers and acceptance criteria from QA (role from Integrations > Developers, no subsystem counts as QA); both become ticket sections, and QA is @mentioned in a ticket comment when acceptance criteria are missing
- Velocity: `whoami` returns `ticket_role`; ticket creator skill asks for the missing part before the preview and can fill pending sections later
- Velocity: opt-in end-to-end test `TestMCPTicketTestingE2E` (fake YouTrack, throwaway users), run on a throwaway local Postgres

### 2026-11-23
- Velocity: feature epics in YouTrack (Type Epic, Subsystem Epic, tickets linked as "subtask of"); 5 epics created for Composer, Universal Search, Content Visibility and Locks, AI Response Token Limits and Realtime Voice
- Velocity: new `list_youtrack_epics` tool; `create_youtrack_ticket` needs an epic or `standalone: true` for features and enhancements and can create epics; search and ticket details show each ticket's epic; `edit_youtrack_ticket` to Epic also sets Subsystem Epic

### 2026-11-23
- Velocity: when someone answers a DM Velocity sent for you, the bot now only replies "Let me check." instead of saying it passed the message on to you by name; Slack DM relay logs moved to the readable log format

## 2026-11-25: No Uncategorized cards
- Every ticket now goes under an epic: its feature epic, or one of four catch-all epics (Bugs ARD-3258, Enhancements ARD-3259, Regressions ARD-3260, Hotfixes ARD-3261). Features and tasks with no feature epic use Enhancements.
- `create_youtrack_ticket` always links an epic (no more `standalone`); `edit_youtrack_ticket` moves a ticket to its new type's catch-all epic on a type change. YouTrack workflow rule added in `docs/youtrack-workflows/`.
- Backfilled Sprint 15 and 16: 70 tickets linked, catch-all epics added to both sprints. Older sprints untouched.
- Bugs, Regressions, Hotfixes and Enhancements are now the default swimlanes of every new sprint; a closed one is reopened, a missing one created. Edit and delete tools refuse to change or delete them. YouTrack workflow `velocity-epic-swimlanes` installed on ARD (links tickets on create or type change, keeps catch-all epics open); type change tested live on ARD-3157 and ARD-3150.

## 2026-11-26: Guided new sprint

- `create_sprint` has a `plan: true` mode that suggests the next name, Monday to Friday dates (two weeks or one) and lists the last sprint's tickets by column.
- The MCP instructions now make the agent ask name, dates and which columns to carry over (to do, in progress, blocked, or custom) before creating, then move the picked tickets in one confirmed step. Bugs, Regressions, Hotfixes and Enhancements are always added.
- Checked live, read-only, on Ardoise Board: Sprint 17, 2026-12-07 to 2026-12-18.


## 2026-11-29: Day Track review and fixes
- Full code review of Day Track (page, API, Slack scanner, YouTrack sync, auto-send, MCP tools) found 16 bugs; 15 fixed on branch `fix/daytrack-review`, one commit each. The midnight "12:05 PM" one didn't reproduce on current Chrome, so no change.
- Data loss: one-step move endpoints between Today's Log and Planned; a reopened ticket's taken ref no longer makes a save do nothing; deleted-ticket cleanup scoped to today's unsent entries and only on a confirmed deletion; the in-progress sync only cleans up its own rows.
- Times: YouTrack sync, Slack scan, auto-send, endpoint default dates and the page now use the user's Day Track timezone instead of UTC or a hardcoded India time.
- Also: whole-word Slack keywords, character-safe ticket name cuts, report in time order, fewer YouTrack calls, no em dash in the Slack report, MCP logs via slog.
- Known, not from this work: `TestDayTrackArgsErrorIsReadable` and `TestPrettyRequestLine` already fail on dev. `DayTrackPage.tsx` and `daytrack_handler.go` are still over the 700 line limit.

## 2026-11-30: Day Track second review pass
- Ponytail review of all Day Track code; 11 fixes on `fix/ponytail-review`, one commit each, merged into `fix/daytrack-review` and then dev, both without fast forward.
- Re-tests and second QA rejections on a later day are logged (the day is in the key); webhook entries use the user's timezone; the webhook's Tickets Created name is cut by character; the page header and exports show the right date in every timezone; the open-page sync waits for the timezone.
- AI-reworded exports keep names on the right entries (ignored when the AI line count differs); `CatPill` moved out of the page; Carry All Unfinished moves open Planned items to the next day; exports use `dayTrackApi.getEntriesRange`; unused ref checks removed; opt-in e2e case for a ticket finished twice.
- Kept as is on purpose: typo-tolerant Slack keywords and "will be back" read as back.
- The first day after deploy, a ticket already verified that day can get one extra Verified entry because the key format changed.

## 2026-12-01: MCP tells clients to reconnect after tool changes
- Each MCP token now stores a fingerprint of the tool list and instructions it last loaded (`user_mcp_tokens.tools_version`, set on `tools/list`). When it differs from the server's (`mcpToolsVersion` in `mcp_tools_version.go`), every tool result gets one extra text block asking the assistant to tell the user to reconnect Velocity. Reconnecting reloads the tools and the note stops.
- Chosen over `notifications/tools/list_changed` because claude.ai breaks on the GET stream that push needs (see the `initialize` comment in `mcp.go`).
- On the first deploy every client sees the note once, since no token has a fingerprint yet. Checked end to end against a throwaway local Postgres; the dev database wasn't reachable from here.

## 2026-12-02: Deployment report tool output as Slack bullets
- `generate_deployment_report` now writes each ticket as `• <https://loop.youtrack.cloud/issue/ARD-123|ARD-123> Subsystem: fix`, with bold group headings and empty groups left out. The tool description tells assistants to keep that format. The tab's Copy text is unchanged.

## 2026-12-02: MCP follows the team's YouTrack ticket guideline
- New tools `post_implementation_comment` (developer, before testing) and `post_test_comment` (tester, after testing). Each posts the guideline's fields under a fixed bold heading and refuses to post with any field empty.
- The "no comment, no move" rule lives in the YouTrack workflow `handoff-comments` (rule `require-handoff-comments`, attached to Ardoise), so it covers board drags and Velocity moves alike. On Features and Enhancements created from 2026-12-02, the person moving the ticket must have commented on it before moving it to Dev or Mobile Done (developer) or Ready for Stage, Ready For Prod or Verified (QA). Any wording counts. First version matched fixed headings and blocked ARD-3203 (hand-written test comment, ticket older than the rule); replaced by the author check.
- `edit_youtrack_ticket` and `bulk_update_tickets` recognise that refusal and tell the AI to ask for a comment (or draft one), post it with `add_youtrack_comment` once approved, then retry.
- Type is now only Feature, Enhancement, Bug, Regression, Task or Epic. Priority is read from the board's Priority field, minus Show-stopper (P levels are client findings, A levels our own). Both required on create. Hotfix is no longer a type: any P0 or A0 ticket goes under the Hotfixes epic.
- A move YouTrack's rule refuses now comes back from `PUT /youtrack/issues/{id}` and `PATCH .../state` as 422 with the rule's own sentence. The Board, Sprint Pulse, the ticket panel and Day Track put the ticket back and show it in the Dashboard toast (`showToast` in `services/toast.ts`, any page can raise it).

## 2026-12-03
- ChatGPT could not connect to the Velocity MCP: sign-in only allowed returning to Claude or localhost. Added chatgpt.com and chat.openai.com to the allowed and trusted hosts, made the consent error text app neutral.
- Login: Google sign-in button now rounded (`shape: pill`).
- Frontend type check runs again (tsconfig `ignoreDeprecations` was "6.0" on TS 5.9) and is now at 0 errors. Found and fixed real bugs on the way: report config and hotfix rules saves stored empty values (backend read the body unwrapped, frontend sends `{report_config}` / `{hotfix_rules}`); Developer Load ignored configured column roles (`wfConfig.column_hierarchy` on the hook object); deployment section toggle passed the click event as `autoOpen`. Several `api.ts` methods now typed as the server sends them (unwrapped).
- `npm run dev` now has a third pane, `deploy` (scripts/deploy-watch.mjs): after 5s it shows the last dev deploy, then for each new pipeline a header, step results, the real job logs, a progress bar every 5s and the result. Uses Node fetch with the glab token, since glab's own DNS lookup times out on this Mac. `npm run deploy:watch` runs it alone.

## 2026-12-21: Ticket history from YouTrack, other projects
- `get_youtrack_ticket` reads its status history from YouTrack's activity log instead of `issue_state_log`. ARD-3076 went from 2 recorded moves to all 6. The now unused `GetStateLogForIssue` is gone.
- `activitiesToStateLogs` takes the previous column from YouTrack, so the first move has one too (it was empty). The sprint board and QA summary share it.
- `search_youtrack_tickets` takes `project`. When a ticket or project can't be read, both tools name the projects the account can see.
- APY and ADN were blocked in YouTrack, not Velocity: the account (`simran`) had no role on them. Access was granted the same day. Checked live: history on APY-1, APY-746 and ADN-970, and search in both. The role also allows creating, editing and deleting tickets there, not only reading.
- Found while checking: `unresolved_only` with `project: APY` failed, because it excluded ARD's closed columns and APY has none of them. It now uses the searched project's columns.
