# Changelog

## 2026-12-03

### Bug Fixes
- Saving report settings from PM Reports keeps your tracked columns and blocked states
- Developer Load now sorts tickets by the column roles you set in Integrations
- The deployment report section list button opens and closes again
- Saving report settings or hotfix rules in Integrations now keeps them, instead of clearing them
- ChatGPT can now connect to Velocity, where before the sign in was blocked as not valid


### Enhancements
- Sprint Pulse loading placeholders stretch to the right width
- The connection page no longer tells ChatGPT users to start again from Claude
- The Google sign in button on the login screen now has rounded corners

### Features
- npm run dev now shows the dev deploy live, with progress, real logs and the result

## 2026-12-02

### Enhancements
- When a ticket move is blocked because it needs a comment, the AI asks for one, posts it once you approve and moves the ticket
- Ticket Type and Priority follow the team guideline: Priority uses the board's own values, Show-stopper is no longer used, and P0 and A0 tickets go under Hotfixes
- `generate_deployment_report`: each ticket is now a Slack bullet with its ID linked to YouTrack, group headings are bold and empty groups are left out


### Features
- `post_test_comment`: QA posts what they tested and the result on a ticket in the team format, after you approve the text
- `post_implementation_comment`: developers post what they built on a ticket in the team format, after you approve the text

### Bug Fixes
- A ticket move YouTrack refuses now puts the ticket back and shows why, on the boards, the ticket panel and Day Track
- When YouTrack refuses a ticket move, Velocity now passes on YouTrack's reason instead of a raw error

## 2026-11-28

### Bug Fixes
- Calling a Velocity tool that was removed or renamed now also tells you to reconnect, instead of only saying the tool is unknown
- Opening Day Track now syncs YouTrack for your own today, so open tickets no longer jump to tomorrow for people outside India
- Carry All Unfinished now moves every open item in Planned & Carry Over to tomorrow, instead of always carrying nothing
- AI-reworded Day Track exports no longer put a task's new name on the wrong entry when the AI skips a line
- Tickets you create, verify, fix or reject in YouTrack now log to Day Track in your own timezone
- The Day Track page header and exports no longer show the day before when your timezone differs from your computer's
- Tickets you create with emoji or curly quotes in a long title now get their Tickets Created entry in Day Track
- Re-testing or rejecting a ticket again on a later day now shows up in Day Track instead of being skipped as a duplicate
- The Day Track page now uses your Day Track timezone for today's date, the Now buttons and the timer
- The Day Track page loads faster and makes far fewer YouTrack calls when you add or edit entries
- `update_daytrack_entry`: moving an old entry back to planned now puts it on today's list instead of hiding it on the old day
- The Day Track Slack report now lists each section's items in time order
- Posting, previewing and deleting a Day Track Slack report now use your local date when none is given, not the server's
- The daily Day Track auto-send now posts at 11:50 PM in your own timezone, for your own date
- Long YouTrack ticket names with emoji or curly quotes now get logged to Day Track instead of failing to save
- Slack auto-logging now matches whole words, so unavailable, backend and back from lunch are read correctly
- Scanning Slack by hand now logs sign in, sign off and breaks in your Day Track timezone instead of UTC
- Ticket entries pulled in from YouTrack now show your local time and land on the right day
- Ticket items you carry to Planned & Carry Over no longer disappear on the next YouTrack sync
- Day Track no longer deletes ticket entries when YouTrack can't see the ticket's project or its address is set wrong
- A deleted YouTrack ticket now only removes today's unsent Day Track entries, not other days or other people's sent reports
- Guide images are only served to signed in users
- Feature epics no longer show up as work anywhere in Velocity, new epics appear on the board straight away, and moving tickets between sprints never touches epics
- Claude can now edit and delete the Slack DMs Velocity sends, queued DMs keep the right message so Delete from Slack works, and edits update the text shown in Claude Queue
- Claude actions show the full Slack message laid out like Slack, with line breaks, bullets and bold, and a Show full message toggle for long ones, instead of a cut-off two-line preview
- When Claude can't find a Velocity message to delete in the place you named, it now tells you where that message was actually sent instead of asking for a link


### Enhancements
- The reconnect reminder is now said once per conversation and works for any AI app, not only Claude Code
- `add_daytrack_entries`: finished work can now be logged on a future date when you ask for that date
- The Day Track page does much less work while the timer runs, so long days stay smooth
- Day Track Slack reports show a task's note in brackets instead of after an em dash
- `add_daytrack_entries`: drafts each entry as "Project: what changed" and asks you to add it as is or edit it before saving
- create_sprint: asks the sprint name, dates and which columns to carry over before creating it, then moves those tickets into the new sprint
- Every ticket now goes under an epic, and every sprint always has Bugs, Regressions, Hotfixes and Enhancements rows, so no card shows as Uncategorized
- Board can be grouped by Subsystem, and grouped lanes now respect the search, assignee, priority and subsystem filters instead of ignoring them
- Board top bar is cleaner, with a ticket count that says what it counts, no YouTrack badge, and a new Subsystem filter built from your project subsystems
- `create_youtrack_ticket`: new tickets end with a "#Created by Velocity 🤖" line, linked to Velocity, that AI edits can't remove
- `get_youtrack_ticket`: shows the status history, every column move with who moved it, when, and how long it sat in the previous column

### Features
- Velocity now tells you to reconnect it in your AI app when its tools change, so you never miss new or updated tools
- Tickets created in YouTrack are filed under their Bugs, Regressions, Hotfixes or Enhancements row automatically, and those rows never close
- Signed in users can open a step by step guide for moving cards into epic swimlanes at /demo/epic-swimlanes

### Refactors
- Day Track month and range exports load entries through the shared Day Track API call
- Remove Day Track ticket checks that nothing uses any more, now that moves happen in one step

## 2026-11-27

### Enhancements
- `add_daytrack_entries`: drafts each entry as "Project: what changed" and asks you to add it as is or edit it before saving


## 2026-11-26

### Enhancements
- Board can be grouped by Subsystem, and grouped lanes now respect the search, assignee, priority and subsystem filters instead of ignoring them
- Board top bar is cleaner, with a ticket count that says what it counts, no YouTrack badge, and a new Subsystem filter built from your project subsystems
- `create_youtrack_ticket`: new tickets end with a "#Created by Velocity 🤖" line, linked to Velocity, that AI edits can't remove
- `get_youtrack_ticket`: shows the status history, every column move with who moved it, when, and how long it sat in the previous column
- PM Assistant redesigned: questions fly from a glowing input into a thinking orb that turns green and unfolds into the answer card, and Delay Analysis ticket IDs no longer run under their bars
- create_sprint: asks the sprint name, dates and which columns to carry over before creating it, then moves those tickets into the new sprint


### Bug Fixes
- Claude can now edit and delete the Slack DMs Velocity sends, queued DMs keep the right message so Delete from Slack works, and edits update the text shown in Claude Queue
- Claude actions show the full Slack message laid out like Slack, with line breaks, bullets and bold, and a Show full message toggle for long ones, instead of a cut-off two-line preview
- When Claude can't find a Velocity message to delete in the place you named, it now tells you where that message was actually sent instead of asking for a link
- Claude can no longer send Slack messages to #project-managers by copying an example channel ID, messages sent by channel ID show the channel name, and Claude actions show a preview of what was sent

## 2026-11-25

### Bug Fixes
- Guide images are only served to signed in users


### Features
- Tickets created in YouTrack are filed under their Bugs, Regressions, Hotfixes or Enhancements row automatically, and those rows never close
- Signed in users can open a step by step guide for moving cards into epic swimlanes at /demo/epic-swimlanes

### Enhancements
- Every ticket now goes under an epic, and every sprint always has Bugs, Regressions, Hotfixes and Enhancements rows, so no card shows as Uncategorized

## 2026-11-23

### Enhancements
- Connected AI assistants now leave feature epics out when counting a sprint's tickets and suggest the right epic before creating a feature
- `create_sprint`: adds every open feature epic to the new sprint so the board keeps one row per epic
- Sprint numbers no longer count feature epics as tickets, and moving a sprint's tickets to the next sprint takes its epics along
- Deployment Report now groups each feature's tickets under its epic and shows the epic next to each ticket
- `generate_deployment_report`: lists each feature epic first under "Features in this release", and only real epics count as a ticket's epic
- Chats now label the bot's short holding reply as "holding reply"
- when someone replies to a Slack DM sent for you, the bot now just says "Let me check." instead of saying it passed their message on to you
- `edit_youtrack_ticket`: changing a ticket to Epic also marks it so it shows up in the epic list
- `create_youtrack_ticket`: features and enhancements are added to an epic or marked standalone, and new epics can be created
- `get_youtrack_ticket`: shows the epic a ticket belongs to
- `search_youtrack_tickets`: shows which epic each ticket belongs to


### Features
- `list_youtrack_epics`: see every open feature epic, how many there are, and the tickets in each

### Bug Fixes
- Feature epics no longer show up as work anywhere in Velocity, new epics appear on the board straight away, and moving tickets between sprints never touches epics
- Deployment Report copy and preview show only the tickets from the latest run, Cancel and failed tickets no longer freeze the run, and a warning shows when the list was cut off at 200
- Deployment report warns when a ticket list stops at 200 tickets, reads ticket descriptions again and waits the right time when the AI asks for an hour
- PM Reports no longer goes blank when a ticket has never been In Progress
- Slack messages with tables now send when cells hold ticket links, and links and priority codes in tables show properly

## 2026-11-18

### Enhancements
- `create_youtrack_ticket`: developers must add testing scenarios and QA must add acceptance criteria, and QA is asked in a ticket comment when theirs is missing


## 2026-11-11

### Enhancements
- server logs are now easy to read, with colors, emojis, plain-language lines and your name on each request, and storage uploads are logged too
- tickets created or edited from connected tools now start with their priority and subsystem, like "A3 FE MC: Fix login button"


### Bug Fixes
- fixed a database setup step that failed with an error on every server start
- connected tools no longer add work to your Day Track on their own, they only add entries when you ask and then confirm the list

### Features
- every server request, connected tool call, background job and outside service call is now logged with a request ID, crashes no longer take the server down, and admins can read saved warnings and errors

## 2026-11-05

### Features
- finished work is now reported as one line per fix and added to Day Track one entry at a time
- `add_daytrack_category`: create a custom Day Track category when you ask for one
- `send_daytrack`: preview your Day Track report and post it to your Slack channel, or update the post already sent
- `delete_daytrack_entry`: remove Day Track entries and see exactly what was removed
- `update_daytrack_entry`: change a Day Track entry, mark it done or move it back to in progress
- `add_daytrack_entries`: add your work to Day Track, one line per task, with the category and time filled in for you


### Enhancements
- `get_daytrack`: now lists entry IDs and your planned and in-progress items, and shows if the day was posted to Slack

## 2026-11-04

### Enhancements
- Pass to bot button is the right size and keeps a steady pointer on hover
- Chats AI rewrites keep possessives and hyphenated words correct, and renaming a rephrase bot on the Bots page keeps it working
- Chats AI rewrites never use apostrophes or dashes, their prompts are now editable on the Bots page, and replies sent from Chats no longer add your name


### Bug Fixes
- Confirmation popups now show a proper confirm button that matches the app, and close with the Escape key
- Slack emoji now show as real emoji in Chats and other message views instead of codes like :wave:

### Features
- Chats now show Slack profile photos, a jump to latest button, smoother new messages and a slimmer reply box that always stays on screen

## 2026-11-03

### Bug Fixes
- Closed a hole where the Claude connector Deny button could be abused by a crafted link, and locked the sign-in page so it cannot be embedded in other sites
- Closed a security hole in the Claude connector sign-in so a connector can only ever be linked to the account you chose, with a clear Connecting as screen and a Switch account button
- Fixed the Chats AI buttons (polite and sound human) failing with a try again error
- Chats now show each person's real name and Slack profile photo instead of a raw user ID and initials
- Fixed the Chats page layout breaking in the middle, where the empty state was squeezed into a narrow column with its text cut off
- Long Day Track updates now post to Slack in full as continued messages instead of being cut off, and updating or deleting them handles every part


### Enhancements
- Admins can now read and answer every DM between people and the Velocity bot, with replies passed back to the admin instead of the bot
- Velocity bot replies now fit the message, from a two word thanks to a few short lines, and stay accurate

### Features
- New Chats reply box that no longer hides under the assistant bubble, with AI buttons to make a message polite or sound human, and an undo
- New Chats tab in Slack where admins read DM conversations, reply as Velocity, and hand a chat back to the bot
- When someone answers a DM Velocity sent for you, the bot stays quiet and tells you what they said instead of joking back

## 2026-10-30

### Enhancements
- Board can be grouped by Subsystem, and grouped lanes now respect the search, assignee, priority and subsystem filters instead of ignoring them
- Board top bar is cleaner, with a ticket count that says what it counts, no YouTrack badge, and a new Subsystem filter built from your project subsystems


## 2026-10-29

### Enhancements
- `create_youtrack_ticket`: new tickets end with a "#Created by Velocity 🤖" line, linked to Velocity, that AI edits can't remove


## 2026-10-27

### Bug Fixes
- Claude can now edit and delete the Slack DMs Velocity sends, queued DMs keep the right message so Delete from Slack works, and edits update the text shown in Claude Queue


### Enhancements
- `get_youtrack_ticket`: shows the status history, every column move with who moved it, when, and how long it sat in the previous column

## 2026-10-26

### Enhancements
- PM Assistant redesigned: questions fly from a glowing input into a thinking orb that turns green and unfolds into the answer card, and Delay Analysis ticket IDs no longer run under their bars


### Bug Fixes
- Claude actions show the full Slack message laid out like Slack, with line breaks, bullets and bold, and a Show full message toggle for long ones, instead of a cut-off two-line preview
- When Claude can't find a Velocity message to delete in the place you named, it now tells you where that message was actually sent instead of asking for a link
- Claude can no longer send Slack messages to #project-managers by copying an example channel ID, messages sent by channel ID show the channel name, and Claude actions show a preview of what was sent

## 2026-10-19

### Enhancements
- Theme background colour now tints every card, menu, left nav and header with matching Page, Panel and Hover shades, the accent colour reaches every highlight, and the developer dropdown search sits cleanly inside its menu
- Activity Feed has a team roster showing who is working now, their latest update, finished and blocked tickets and last active, and clicking a person filters the timeline. Team and Activity sit in separate cards, the activity list fills the page with pinned headings, and numbers are readable in light mode


### Features
- Theme colours can be picked from a colour wheel as well as the classic picker, with a Classic or Wheel switch on each colour card that is remembered

## 2026-10-17

### Features
- Dev Activity Skyline shows a year of dev done, QA tested and deployed tickets as a heat map or 3D skyline, filterable by person, with a click-through list of each day's tickets
- Gantt chart redesigned: tasks grouped by status with owner and status columns, week and day timeline, progress bars, today line, Today/prev/next and zoom controls, and arrows that jump to tasks out of view. Gantt tasks also show their real status, owner and priority again


### Bug Fixes
- Skyline hover tooltips and stats are no longer cramped, with proper spacing around the text in both the heat map and 3D views
- Developer pickers on every Dev Activity tab show each person's profile picture, including the selected person on the picker button
- Dev Activity shows people's YouTrack profile pictures on every tab instead of just their initials
- Dev Activity Feed scrolls again and shows every developer, and Developer Cards, Transition Log and Lifecycle Heatmap get their proper layouts back
- npm run dev starts again instead of hanging forever while it checks whether the backend port is free

### Enhancements
- Dev Activity Feed is now a day-by-day team timeline with developer filter chips, colour-coded moves and expandable ticket journeys
- Dev Activity tabs show loading placeholders shaped like the real content instead of an animated bars loader

## 2026-10-16

### Enhancements
- Claude actions in Slack > MCP Activity show ticket and search results as readable, colour-highlighted JSON that expands with Show all, instead of one long line of raw text


## 2026-10-13

### Bug Fixes
- Velocity Bot answers how many tickets are blocked, in progress or done in the current sprint, counted the same way as the navbar (it used to search ticket titles and say none were blocked)
- Velocity Bot can look up YouTrack tickets in Slack again, using the YouTrack connection of the person messaging it instead of saying the integration is down


## 2026-10-12

### Features
- Knowledge Base page for admins, to upload team documents or write notes, see how each one was split and test what Velocity Bot would answer
- Team knowledge base, so Velocity Bot and Claude can answer questions about who is who and how the team works from documents admins upload (Markdown, PDF, Word, Excel, PowerPoint, CSV, text and more)
- Velocity Bot remembers the conversation, so follow-ups like "what is this?" in a thread or DM get a real answer, including replies to messages sent through Claude


### Enhancements
- Calendar page background gradient now fills the whole screen and scales on all screen sizes
- Slack > MCP Activity shows both Velocity Bot conversations and Claude's connector actions with a switch, each with pages and a 10/20/30/40/100 per-page choice; the old /mcp-activity page now opens there
- MCP Activity has pages (25 per page) with the real total and failed counts, instead of one long list capped at 200
- Knowledge Base understands messy, unstructured files: long text without paragraphs is split per person with an AI summary for each part, PDFs read more cleanly, and files that read badly get a warning
- Knowledge Base page has an always-visible upload card with drag and drop, live upload progress and indexing status for each file
- Top KPI cards show a loading skeleton, and the number count-up is slower and smoother
- Dashboard numbers now count up smoothly when they load or change
- Ticket detail no longer shifts or jumps while the details finish loading
- Ticket detail box opens with a loading skeleton and no longer flashes when the details finish loading
- Ticket creator and updater names stand out in the accent colour, and Sprint Pulse remembers your selected view after a refresh
- Ticket detail now shows who created the ticket and who last updated it, next to the dates
- Every message in Velocity now shows formatted, including the Slack inbox, Velocity Bot conversations, notifications, reminder notes and saved templates
- Messages in Update Reminders and Slack Messages now show formatted, with real tables, bold text and names instead of raw Markdown
- Knowledge base splits PDFs and text documents by paragraph, one person or topic per chunk, so answers about who did what are accurate
- Remove the Refresh button from the Knowledge Base page, it updates on its own
- Knowledge base works with Groq alone, understanding reworded questions without a Gemini key, gives everyone the same answers, and pages no longer show a needless scrollbar

### Bug Fixes
- Velocity Bot finds people in PDFs whose text came out glued together, like Sandeep in the Ardoise operations log, and keeps each person in their own chunk
- Velocity Bot understands replies to older DMs, so "what is this" days after a ticket message explains that ticket
- Blocked issue notifications show the real ticket IDs (like ARD-3034) instead of YouTrack's internal numbers

## 2026-10-07

> 🧰 **10 new MCP tools and 2 upgraded ones.** Claude can now read ticket comments and screenshots, move tickets in bulk, create sprints, read Slack, check your DayTrack and build deployment reports.

### Features
- `whoami`: Tells Claude who you are (Velocity account, YouTrack login, Slack ID, board, current sprint, timezone), so requests like "my tickets" just work.
- `get_daytrack`: Reads your DayTrack for a day or a date range, with totals per day and per category. Admins can read anyone's DayTrack.
- `read_slack_messages`: Reads recent messages from a channel or your DM with Velocity, or a whole thread from a Slack message link. Shows real names, never raw user IDs.
- `get_slack_mentions`: Lists messages where someone @mentioned you and flags the ones still waiting for your reply.
- `bulk_update_tickets`: Moves many tickets at once, to another column or to the next sprint (e.g. "move all Dev tickets to next sprint"). Works on the current sprint of your board by default and always shows a preview before changing anything.
- `create_sprint`: Creates a new sprint on your board. The name defaults to the next number (Sprint 13 → Sprint 14), and Claude asks you for the dates.
- `add_youtrack_comment`: Posts a comment on a ticket in proper YouTrack format, with @mentions, tables, code blocks and image attachments.
- `edit_youtrack_comment` / `delete_youtrack_comment`: Edits or deletes your own comments. Other people's comments are always refused.
- `generate_deployment_report`: Builds the deployment report for the columns you pick (e.g. Stage + Ready for Stage), with options to exclude website tickets or specific ticket IDs.

### Enhancements
- `get_youtrack_ticket`: Now returns the full comment thread, attachments and screenshots, so Claude can tell whether a ticket is resolved and who still owes a reply.
- `search_youtrack_tickets`: New filters for priority, type, subsystem, reporter and dates (e.g. "updated in the last 7 days"), sorting, and an option to skip closed tickets.
- Velocity Bot: When you ask about a ticket in Slack, it now reads the latest comments too.
- Security: The MCP connection only accepts the access token in the request header, never in the URL.
- MCP Activity log: Every tool now shows a readable name.

### Bug Fixes
- Slack tools show times in your timezone, return the newest messages when you filter by time, and open the full thread from a reply link.
- Team members without their own YouTrack connection now use the same board as the admin. Editing or deleting comments requires your own YouTrack connection.
- DayTrack no longer mistakes text like "GPT-5" for a ticket ID. Bulk moves warn you before moving tickets into a sprint that already ended.

## 2026-10-06

### Features
- Velocity Bot conversation history (Slack tab > MCP Activity)
- Velocity Bot sent/queued message context
- Velocity Bot real YouTrack ticket lookup
- Velocity Bot persona rewrite; STYLE: Bot Config redesign
- Slack bot auto-reply, DB-driven persona via MCP
- edit Slack message MCP tool


### Enhancements
- delete_slack_message accepts a Slack message link
- Slack Bot activity logging + bug-fix process rule
- Velocity Bot savage replies stay professional
- Velocity Bot retries on Groq rate limits
- Velocity Bot savage/sarcastic tone
- Velocity Bot persona fixes + tone tweaks

### Bug Fixes
- global_settings.description NULL broke YouTrack fallback

## 2026-10-01

### Features
- render Slack tables natively, split long messages


### Enhancements
- Slack tools accept raw conversation IDs

## 2026-09-30

### Bug Fixes
- truncate long Slack messages


### Features
- instant send + delete MCP tools for Slack
- Day Track category emojis, Slack-exact report

### Refactors
- split DayTrackPage, shrink emojis, log session

### Enhancements
- remove navbar chip progress bars
- render DayTrack Summary as formatted mrkdwn

## 2026-09-23

### Bug Fixes
- login page theme toggle sat at the bottom and scrolled away with the page, pin it to the top-right corner
- dragging in Day Track hijacked scroll on mobile, disable drag below 769px and rely on the Carry/Start buttons there
- manually-created and carried-over in-progress items disappeared from Planned & Carry Over the next day
- stale In Progress tickets never left Planned & Carry Over when moved to Dev directly in YouTrack
- enforce a strict invariant, Today's Log is done-only, Planned & Carry Over is not-done-only
- Day Track drag was free-floating horizontally too, restrict it to vertical movement only
- Pending stat pill ignored in-progress entries already sitting in Today's Log


### Enhancements
- fix apostrophe, "organization's Google account"
- change login copy "company Google account" to "organization Google account"
- contain Day Track page width on mobile so it can't force the whole page to zoom out

## 2026-09-22

### Features
- drag tasks between Today's Log and Planned & Carry Over, same drag pattern as the Kanban board
- pull each user's current In Progress YouTrack tickets into Day Track automatically, and add In Progress as a manual entry category
- add a delete button on the Day Track Slack post pill to undo a mistaken send


### Enhancements
- replace native title tooltip on Auto Send chip with a fast, bulleted hover card anchored to the chip
- disable Sign In/Sign Off/Breaks categories when "Still in progress" is checked
- keep the Day Track header bar on one line, force nowrap and trim the posted-status indicator down to a single icon button instead of a separate pill+dot; shorten the subtitle to "Daily Time Log"
- instant optimistic UI for Day Track drag/carry/start, with rollback animation on failure
- make in-progress rows in Today's Log clearly stand out, pulsing dot, "In Progress" label instead of "active", left-accent row tint
- replace native "Still in progress" checkbox with a custom animated one that matches both themes
- move the "Still in progress" checkbox above Category, right below Task Name
- refine Day Track delete-post UI (bigger, clearer bin icon, no wrap) and handle already-deleted Slack messages gracefully

### Bug Fixes
- auto-pulled YouTrack "In Progress" tickets now land in Planned & Carry Over, not Today's Log
- manual entries with no end time were always marked In Progress even with the "Still in progress" checkbox left unchecked
- make "In Progress" a status, not a category, so finishing a task or carrying it forward no longer needs a manual category change

## 2026-09-21

### Enhancements
- shorten the "Posted" pill and make the Day Track toolbar scroll instead of wrapping, so it never breaks the bar layout
- richer Auto Send hover tooltip on Day Track, shows send time, channel, and what happens before sending
- pull latest YouTrack ticket activity before the Day Track auto-send job posts, matching the manual sync + post flow
- separate Sign In/Sign Off/Breaks entries in Day Track log with a divider noting they're excluded from the Slack report


### Bug Fixes
- add theme to MEMBER_PAGES so non-admin/PM users aren't redirected away from the Theme tab

### Features
- auto-send Day Track update to Slack daily at 11:50 PM IST, with an on/off toggle (time is not user-configurable)

## 2026-09-15

### Bug Fixes
- isolate MCP OAuth tokens per client so connecting one no longer logs out another


## 2026-09-08

### Features
- log MCP tool activity to DB (7-day retention) and add private admin MCP Activity view


### Enhancements
- drop manual MCP token generate/revoke UI, show plain OAuth connector URL

## 2026-08-26

### Features
- display and edit board and sprint in issue detail panel


### Enhancements
- live-remove deleted YouTrack tickets from DayTrack via webhook + SSE
- make board field editable in issue detail panel
- fix board/sprint fetching using dedicated YouTrack API endpoint

### Bug Fixes
- scope DayTrack YouTrack-deletion pruning to today only, skip once posted
- fix IST timezone throughout Velocity app

## 2026-08-14

### Refactors
- split mcp.go into one file per MCP tool, doc convention in docs/features/mcp-server.md


## 2026-08-13

### Features
- auto-prune DayTrack entries for deleted tickets, post-once-then-update Slack digest
- scope dev-hotfix DayTrack entries to subsystem-owning developers, fix re-entry dedup


### Bug Fixes
- fix DayTrack entries to use IST and record actual start/end duration

## 2026-08-06

### Enhancements
- wire notification bell to real backend data with SSE, fix type/icon mapping, add click-to-navigate and Update Reminders notification events
- center send icon, add fly-out/fly-in animation on send


### Features
- add 'get_youtrack_ticket' tool to fetch ticket details by readable ID, including summary, description, status, and attachments
- hide top-nav clock widget on mobile, and BUG: fix DayTrack horizontal overflow on mobile viewports

## 2026-08-05

### Bug Fixes
- report widget size to host via ui/notifications/size-changed


### Enhancements
- consolidate Slack Intelligence + Update Reminders tabs, fix UAT-found bugs

## 2026-08-04

### Enhancements
- add busy state to paste-split so bulk creation can't be double-submitted
- restructure Slack Intelligence tabs - Messages first, drop fake/duplicate tabs
- embed uploaded attachments inline in ticket description


### Bug Fixes
- fix strict id equality blocking MCP Apps init handshake
- bump MCP initialize protocolVersion to fix broken widget rendering
- fix Dashboard remount loop from stale loading state in useOnboardingGate

### Features
- add MCP Apps interactive UI widgets for create_youtrack_ticket and get_developer_load
- add @mention autocomplete to Slack Messages Hub compose box
- paste-to-split multi-line text into separate DayTrack tasks/subtasks
- add Slack Messages Hub - live 1:1 channel replica in Slack Intelligence

## 2026-08-03

### Features
- add S3-backed file upload to MCP connector for ticket attachments


## 2026-08-01

### Features
- add 5-screen onboarding flow for new users


### Enhancements
- onboarding polish - chip-card picker, completion animation, copy cleanup, YouTrack URL-scheme fix

## 2026-07-31

### Enhancements
- split Sprint Pulse P2/A2 and P3/A3 into dedicated swimlanes


### Features
- add base64 file upload support to upload_youtrack_attachment MCP tool

## 2026-07-22

### Enhancements
- show IST (Asia/Kolkata) timestamps throughout Update Reminders and Claude Queue tabs instead of browser-local time
- add DM user support to Claude Queue — MCP queue_slack_message accepts dm_user param, UI shows channel and person pickers side-by-side when no destination set


### Bug Fixes
- fix get_developer_load to count To Do + In Progress tickets in current sprint only, not all unresolved tickets across entire project
- fix scheduler sending deleted/no-destination messages — atomic UPDATE claim prevents race condition, require destination before sending, add dismiss button for failed messages

## 2026-07-21

### Bug Fixes
- fix LinkIssues Commands API using wrong field for internal IDs (id vs idReadable)
- fix link_youtrack_tickets 405 — switch from links endpoint to Commands API


### Features
- ENHANCEMENT: add Day Track "Development" category auto-logging for To Do/In Progress → Dev/Stage/PROD/Mobile Done transitions, and fix the existing Mobile-verified rule to key off Mobile Done → Verified instead of arrival at Mobile Done
- add ticket links UI in IssueDetailPanel and CreateIssueModal + YouTrack links API

### Enhancements
- auto-sync YouTrack on Day Track open (today only) plus live SSE refresh when a ticket's state changes while the page is open; animate the sync icon in place instead of swapping to a generic spinner
- fix link typeahead query (YQL #ID format), show recent tickets on focus, unified UI in both modals
- move links under description, portal typeahead dropdown, always-visible remove btn
- add issue search typeahead to link input + move links to IssueDetailPanel sidebar

## 2026-07-20

### Enhancements
- add edit, delete, link, upload-attachment MCP tools + fix mcpYTClient to read credentials from DB
- Redesign Developer Subsystem Config — pill-based UI, admin-only write, global scope


### Features
- Added Edidting Ticekt

### Bug Fixes
- fix form-meta returning empty types/subsystems/priorities/states

## 2026-07-18

### Enhancements
- compact board cards
- move priority indicator to top-right chip on board cards (dot + name, replaces absolute attachment anchor)
- improve YouTrack integration UI with Framer Motion animations and error handling
- progressive disclosure YouTrack setup — auto-fetch projects on URL+token fill, board fetch on project select, no save-first required
- add date picking (shared CalendarPicker component) alongside time picking across Claude Queue compose/edit and Quick Send scheduling, so messages can be scheduled for any future date, not just today/tomorrow
- standardize time format to 12-hour (AM/PM) across the app and improve mention rendering in messages


### Features
- add get_sprints MCP tool to Velocity connector for sprint-name resolution
- add get_developer_load and create_youtrack_ticket to Velocity MCP — single connector for Claude ticket creation
- dynamic YouTrack priority colors in board filter

### Bug Fixes
- MCP create_youtrack_ticket — default state To Do, auto-assign to active sprint
- add idReadable to CreateIssue response fields so MCP returns ARD-XXXX format

## 2026-07-17

### Enhancements
- MCP protocol version 2025-06-18 + session ID in initialize response
- Complete light-mode overrides for 502 page — orbit rings, particles, scanner, brand text
- 502 page — full redesign with orbital rings, particles, shimmer scanner, global detection via DOM event, unlimited 2s retry
- Global 502 detection via DOM event + unlimited 2s retry + Framer Motion animations on 502 page
- ClockTimePicker — real-time drag with pointer capture, framer-motion spring animation on hand and thumb, display numbers animate on change
- Replace TimePicker with ClockTimePicker in Claude Queue card (default send time + inline message time pickers)
- MCP connector URL always visible — auto-generate on first open, store plain token in localStorage, remove Regenerate, show Generate only when revoked


### Features
- MCP OAuth 2.1 + manual Claude Queue scheduling
- ClockTimePicker — analog clock-face time selector component, used in Update Reminders rule editor

### Bug Fixes
- remove Mcp-Session-Id from initialize response to stop GET SSE attempt
- fix oauth-protected-resource returning wrong metadata format
- MCP GET/SSE endpoint + Bearer casing for OAuth 2025-06-18 protocol
- Fix @user placeholder and raw channel ID in My Threads — resolve mentions + store channel_name
- Allow members to use Slack scan + label Fetch panel as Test Connection
- Allow members to set their own Slack channel — move SetChannel + SetMonitorChannel to any-auth routes
- fix 5 QA issues in Update Reminders + Claude Queue scheduler

## 2026-07-16

### Enhancements
- MCP connector URL always visible — auto-generate on first open, store plain token in localStorage, remove Regenerate, show Generate only when revoked
- Make Quick Send history consistent with Claude Queue cards; send unscheduled messages at user's default time
- Claude Queue UX — delete confirmation, Slack delete, Quick Send consistency, always-show history
- Make scheduled time on queue card clickable — inline TimePicker saves immediately without entering full edit mode
- Fetch user display name from DB in DayTrack Slack post (no re-login required)
- Prepend user name and date header to DayTrack Slack posts


### Bug Fixes
- Fix 7 QA issues in Claude Queue and Quick Send
- Persist MCP default send time to DB — backend applies it when Claude queues without explicit scheduled_at
- Fix MCP connector URL missing origin when VITE_API_URL is a relative path

### Features
- Accept natural send time in MCP — '3pm', '15:30', '9am' all work
- Simplify MCP tool — message only required, resolve channel by name, resolve @mentions to Slack IDs, inline channel picker for unset messages

## 2026-07-15

### Features
- Enhance Quick Send functionality with mention support and message history
- Update Reminders sub-tab — rule CRUD, roster, dry-run/run-now with diff, quick send, 30-day history

### Bug Fixes
- extractMentions regex didnt handle @ID|display_name Slack mention format
- Fix Update Reminders bugs — null snapshot crash, delivery diagnostics, memory leak, duplicate roster adds, cross-day check window, preview mention humanization

## 2026-07-07

### Enhancements
- Replace all hardcoded accent/danger colors in modals.css with CSS custom properties
- Replace Sparkles icon with Megaphone icon for changelog indicator

---

## 2026-07-06

### Enhancements
- Enable Slack access for member role — members can now read and post to configured Slack channels

---

## 2026-07-03

### Enhancements
- Remove admin credential fallback — YouTrack integration now strictly per-user; members must configure their own token
- Validate YouTrack project ID on save — connection test checks project short name against live YouTrack project list
- Replace all hardcoded colour values in PM Assistant with CSS custom properties

### Bug Fixes
- Fix login flow regression for users with an existing YouTrack integration row
- Fix user_ignored_blocked_tickets migration (was not applying on startup)
- Include CHANGELOG.md in Docker runtime image (was causing 500 on /api/changelog/status in production)
 
 
---

## 2026-07-02

### Features
- Gantt chart tab — interactive sprint timeline with drag/resize bars, dependency arrows, Edit Mode, Day/Week/Month views synced to YouTrack

---

## 2026-07-01

### Enhancements
- WorldClock — double-click to edit timezone, hour snap, day/night icons, pulse dot, IST/CET diff tooltip

### Bug Fixes
- Include subtasks in DayTrack Slack post as nested ◦ bullets under their parent task

---

## 2026-06-24

### Features
- Global per-user parked blocked tickets — DB-backed ignored list, optimistic UI, covers all PM views

### Enhancements
- Health Rings — clickable/hoverable dots, 8-hour watch dots, percentage center label, legend strip

### Bug Fixes
- Fix branch-switch logout (switching sprints no longer signs the user out)

---

## 2026-06-23

### Refactors
- Split SprintPulsePage (1917 lines) into 6 focused files; fix ticket ID display across board, list view, pull panel, and detail view

---

## 2026-06-22

### Features
- Sprint Pulse Live view — real-time animated sprint status board with attention panel and progress ring

### Styles
- Add color legend above Pulse Strips bars

### Bug Fixes
- Fix 6 security vulnerabilities: dev-mode bypass token in production, unauthenticated SSE endpoint, admin credential leak on YouTrack writes, missing AdminOnly guard on whitelist and PM report delete, open developer-config write
- Fix JWT secret lazy-init — `init()` fires before `godotenv` loads `.env`, causing a false FATAL in local dev

---

## 2026-06-19

### Features
- Daily Ops: 6 design views with persisted tab switcher — Health Rings, Mission Control, Stuck Detector, Hotfix Command, Pulse Strips, Snapshot

---

## 2026-06-18

### Features
- Daily Ops: "Done Today" section with corrected role semantics (dev_done only; verified/deployed excluded from developer attribution)

### Bug Fixes
- Include Meetings category in DayTrack Slack post (was explicitly excluded by mistake)

---

## 2026-06-16

### Features
- Complete Velocity brand identity — branded loaders and VelocityLogo across all pages, tabs, empty states, and modals

---

## 2026-06-14

### Features
- In-app changelog / What's New panel with per-user seen state and pulsing indicator

### Enhancements
- Automated CHANGELOG.md updates via commit-msg git hook — no manual changelog entries needed
- CLAUDE.md theming table updated to reference correct CSS variable names

---

## 2026-06-11

### Features
- Sprint Pulse Kanban is now a real swimlane — tier rows × state columns, draggable, with danger pulse
- Sprint Pulse Kanban uses real workflow state columns with drag-and-drop

### Enhancements
- SprintControlsBar shared component — replaces duplicated controls bar across Sprint Dashboard and Sprint Pulse
- Dev Report moved to first tab position
- Replaced "Yesterday" with "Last 2 Days" in date range options

### Bug Fixes
- Fixed issue timelines to include tickets completed in range even if In Progress started earlier
- Fixed `drIsDone` to use exact match; hide loading spinner on report tab
- Fixed pm-custom-dropdown active/hover colours to use theme CSS variables instead of hardcoded values
- Fixed priority badge to show raw YouTrack priority value instead of mapped internal label
- Fixed carousel CSS

### Refactors
- Added reusable `CustomDropdown` component; replaced native selects in Dev Activity page
- Replaced Schedule For `<select>` with `pm-custom-dropdown` in DayTrack Plan Ahead

---

## 2026-06-10

### Features
- Dev Activity — 4-view activity report (Feed, Cards, Log, Heatmap)

### Enhancements
- Restored name header and blank line spacing in DayTrack personal Slack report
- AI Fill: Bot Prompt Migration

### Bug Fixes
- Fixed priority badge showing mapped label instead of raw YouTrack field value

---

## 2026-06-06

### Refactors
- Split dev-activity.css into 6 per-subtab files for maintainability
- Lean CLAUDE.md: moved feature docs to docs/features/, added feature reference table

---

## 2026-06-05

### Features
- Sprint Pulse page — 4-view priority intelligence dashboard (Board, Focus, Signal, Pulse Board)

### Enhancements
- Sprint Pulse as dashboard view; ticket ID/title click + sprint selector integration
- Added Sprint Tracker view

---

## 2026-06-04

### Enhancements
- Fixed Dev Activity: attribution by moved_by, heatmap presence dots, blocked transition, DEV_DONE_STATES, 0-stint filter, priority dot colours
- Fixed Dev Report attribution: use moved_by for done stints, fix ImportHistory assignee fallback
- Fixed velocity dropdown to use pm-custom-dropdown pattern; hide controls in dashboard view
