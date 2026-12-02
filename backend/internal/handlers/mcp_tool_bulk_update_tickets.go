package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	youtrack "github.com/dhindsa/project-management/internal/services/youtrack"
)

// mcpBulkUpdateCap is the max number of tickets one bulk_update_tickets call may change.
const mcpBulkUpdateCap = 100

var bulkUpdateTicketsToolSchema = map[string]interface{}{
	"name": "bulk_update_tickets",
	"description": "Moves many YouTrack tickets at once: a new State (column) and/or another sprint, e.g. 'move blocked tickets to next sprint'. " +
		"Tickets YouTrack refuses to move because the mover hasn't commented are marked needs_comment; follow comment_note. " +
		"Leave out sprint_name unless the user named one: it then uses the CURRENT sprint of the user's board, never the whole project. " +
		"Pick tickets with from_state, from_role ('blocked' for blocked tickets, instead of guessing state names) and/or ticket_ids. " +
		"SAFETY: dry_run defaults to true and changes nothing, returning the exact tickets that would change. ALWAYS show that preview and ask the user to confirm. " +
		"Only after they confirm, call again with the same arguments, dry_run=false and ticket_ids set to the previewed IDs. " +
		"Feature epics are never changed; moving tickets into a sprint also adds the open epics there. If there is no next sprint, ask whether to create one with create_sprint. Max 100 tickets per call.",
	"inputSchema": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"sprint_name": map[string]string{
				"type":        "string",
				"description": "Sprint name from get_sprints, or 'current'. Omit unless the user named one.",
			},
			"from_state": map[string]string{
				"type":        "string",
				"description": "Only tickets in this state/column.",
			},
			"from_role": map[string]interface{}{
				"type":        "string",
				"enum":        mcpWorkflowRoles,
				"description": "Only tickets whose state has this workflow role.",
			},
			"ticket_ids": map[string]interface{}{
				"type":        "array",
				"items":       map[string]string{"type": "string"},
				"description": "Ticket IDs, e.g. ['ARD-123']. With from_state or from_role a ticket must match both. On the real run, the preview's IDs.",
			},
			"exclude_ids": map[string]interface{}{
				"type":        "array",
				"items":       map[string]string{"type": "string"},
				"description": "Readable ticket IDs to leave out.",
			},
			"assignee_login": map[string]string{
				"type":        "string",
				"description": "YouTrack login, from get_developer_configs.",
			},
			"subsystem": map[string]string{
				"type":        "string",
				"description": "Only tickets with this subsystem (exact project value).",
			},
			"to_state": map[string]string{
				"type":        "string",
				"description": "New state/column for every selected ticket.",
			},
			"to_sprint": map[string]string{
				"type":        "string",
				"description": "'next' or a sprint name. Tickets leave their current sprint.",
			},
			"dry_run": map[string]interface{}{
				"type":        "boolean",
				"description": "Default true: only preview. Set false ONLY after the user confirmed the preview.",
			},
		},
		"required": []string{},
	},
}

type bulkTicketPlan struct {
	issue       youtrack.Issue
	readable    string
	state       string
	changeState bool
}

func mcpBulkUpdateTickets(ctx context.Context, h *MCPHandler, userID string, id interface{}, args json.RawMessage) rpcResponse {
	var a struct {
		SprintName    string   `json:"sprint_name"`
		FromState     string   `json:"from_state"`
		FromRole      string   `json:"from_role"`
		TicketIDs     []string `json:"ticket_ids"`
		ExcludeIDs    []string `json:"exclude_ids"`
		AssigneeLogin string   `json:"assignee_login"`
		Subsystem     string   `json:"subsystem"`
		ToState       string   `json:"to_state"`
		ToSprint      string   `json:"to_sprint"`
		DryRun        *bool    `json:"dry_run"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return rpcErr(id, -32602, "invalid arguments")
	}
	dryRun := a.DryRun == nil || *a.DryRun
	a.ToState, a.ToSprint = strings.TrimSpace(a.ToState), strings.TrimSpace(a.ToSprint)
	if strings.TrimSpace(a.FromState) == "" && strings.TrimSpace(a.FromRole) == "" && len(a.TicketIDs) == 0 {
		return toolError(id, "select tickets with from_state, from_role and/or ticket_ids")
	}
	if a.ToState == "" && a.ToSprint == "" {
		return toolError(id, "nothing to do: give to_state and/or to_sprint")
	}

	yt := mcpYTClient(ctx, userID)
	if yt == nil {
		return toolError(id, "YouTrack not configured. Add your YouTrack integration in Velocity → Integrations")
	}
	bc, err := loadMCPBoardContext(ctx, yt, userID)
	if err != nil {
		return toolError(id, err.Error())
	}

	// Scope sprint: the named one, else the current sprint of the selected board.
	scopeRef := strings.TrimSpace(a.SprintName)
	if scopeRef == "" {
		scopeRef = "current"
	}
	source, err := bc.findSprint(scopeRef)
	if err != nil {
		return toolError(id, err.Error())
	}

	// Selection states (union of from_state and from_role).
	fromStates := map[string]bool{}
	var fromList []string
	if fs := strings.TrimSpace(a.FromState); fs != "" {
		st, err := bc.resolveState(fs)
		if err != nil {
			return toolError(id, "from_state: "+err.Error())
		}
		fromStates[strings.ToLower(st)] = true
		fromList = append(fromList, st)
	}
	if fr := strings.TrimSpace(a.FromRole); fr != "" {
		sts, err := bc.statesForRole(fr)
		if err != nil {
			return toolError(id, err.Error())
		}
		for _, st := range sts {
			if !fromStates[strings.ToLower(st)] {
				fromStates[strings.ToLower(st)] = true
				fromList = append(fromList, st)
			}
		}
	}

	toState := ""
	if a.ToState != "" {
		if toState, err = bc.resolveState(a.ToState); err != nil {
			return toolError(id, "to_state: "+err.Error())
		}
	}
	var target *youtrack.Sprint
	if a.ToSprint != "" {
		if target, err = bc.findSprint(a.ToSprint); err != nil {
			return toolError(id, "to_sprint: "+err.Error())
		}
		if target.ID == source.ID {
			return toolError(id, fmt.Sprintf("to_sprint %q is the same sprint the tickets are selected from", target.Name))
		}
	}

	// Board-scoped sprint membership via the agile endpoint (the YQL
	// "sprint:" attribute doesn't reliably match board sprints).
	all, err := yt.GetAllSprintIssuesWithEpics(ctx, source.ID)
	issues := youtrack.WithoutEpics(all) // feature epics are never selected, see addOpenEpicsToSprint
	epicIDs := map[string]bool{}
	for _, is := range all {
		if youtrack.IsFeatureEpic(is) {
			epicIDs[strings.ToUpper(is.IDReadable)] = true
		}
	}
	if err != nil {
		return toolError(id, fmt.Sprintf("failed to fetch issues of sprint %q: %s", source.Name, err))
	}

	wanted := upperSet(a.TicketIDs)
	excluded := upperSet(a.ExcludeIDs)
	found := map[string]bool{}
	var plans []bulkTicketPlan
	for _, is := range issues {
		readable := is.IDReadable
		if readable == "" {
			readable = is.ID
		}
		key := strings.ToUpper(readable)
		if len(wanted) > 0 {
			if !wanted[key] {
				continue
			}
			found[key] = true
		}
		if excluded[key] {
			continue
		}
		state := youtrack.GetStatus(is)
		if len(fromStates) > 0 && !fromStates[strings.ToLower(state)] {
			continue
		}
		if a.AssigneeLogin != "" {
			au := youtrack.GetAssignee(is)
			if au == nil || !(strings.EqualFold(au.Login, a.AssigneeLogin) || strings.EqualFold(au.FullName, a.AssigneeLogin)) {
				continue
			}
		}
		if a.Subsystem != "" && !strings.EqualFold(youtrack.GetSubsystem(is), strings.TrimSpace(a.Subsystem)) {
			continue
		}
		p := bulkTicketPlan{issue: is, readable: readable, state: state}
		p.changeState = toState != "" && !strings.EqualFold(state, toState)
		if !p.changeState && target == nil {
			continue // already in the target state and no sprint move
		}
		plans = append(plans, p)
	}
	var notInSprint []string
	var skippedEpics []string
	for _, tid := range a.TicketIDs {
		key := strings.ToUpper(strings.TrimSpace(tid))
		switch {
		case epicIDs[key]:
			skippedEpics = append(skippedEpics, strings.TrimSpace(tid))
		case !found[key]:
			notInSprint = append(notInSprint, strings.TrimSpace(tid))
		}
	}

	if len(plans) > mcpBulkUpdateCap {
		return toolError(id, fmt.Sprintf("%d tickets match, more than the %d per call limit. Narrow the selection (assignee_login, subsystem, exclude_ids, ticket_ids) and run in batches", len(plans), mcpBulkUpdateCap))
	}

	ytBaseURL := strings.TrimRight(yt.GetBaseURL(), "/")
	result := map[string]interface{}{
		"dry_run":       dryRun,
		"board":         map[string]string{"id": bc.BoardID, "name": bc.BoardName},
		"source_sprint": source.Name,
		"selected_by":   map[string]interface{}{"states": fromList, "ticket_ids": a.TicketIDs, "exclude_ids": a.ExcludeIDs, "assignee_login": a.AssigneeLogin, "subsystem": a.Subsystem},
		"target_state":  toState,
		"target_sprint": "",
		"count":         len(plans),
		"not_in_sprint": notInSprint,
		"skipped_epics": skippedEpics, // feature epics are never moved or changed
		"sprint_issues": len(issues),
	}
	if target != nil {
		result["target_sprint"] = target.Name
		if w := finishedSprintWarning(target, time.Now()); w != "" {
			result["warning"] = w
		}
	}
	if len(notInSprint) > 0 {
		result["not_in_sprint_note"] = fmt.Sprintf("These ticket_ids are not in sprint %q on this board, so they are skipped. Pass sprint_name if they live in another sprint.", source.Name)
	}

	rows := make([]map[string]interface{}, 0, len(plans))
	succeeded, failed, needComment := 0, 0, 0
	for _, p := range plans {
		row := map[string]interface{}{
			"id":             p.readable,
			"summary":        p.issue.Summary,
			"current_state":  p.state,
			"current_sprint": source.Name,
			"url":            fmt.Sprintf("%s/issue/%s", ytBaseURL, p.readable),
		}
		if au := youtrack.GetAssignee(p.issue); au != nil {
			row["assignee"] = au.Login
		}
		if p.changeState {
			row["new_state"] = toState
		} else if toState != "" {
			row["new_state"] = toState + " (already)"
		}
		if target != nil {
			row["new_sprint"] = target.Name
		}
		if !dryRun {
			if errs := applyBulkPlan(ctx, yt, p, toState, source, target); len(errs) > 0 {
				failed++
				row["ok"] = false
				row["errors"] = errs
				if strings.Contains(strings.ToLower(strings.Join(errs, " ")), "no comment, no move") {
					row["needs_comment"] = true
					needComment++
				}
			} else {
				succeeded++
				row["ok"] = true
			}
		}
		rows = append(rows, row)
	}
	result["tickets"] = rows
	if target != nil && len(plans) > 0 {
		// Epics stay in the source sprint for its board rows; the target just gets them too.
		if dryRun {
			result["epics_note"] = fmt.Sprintf("Any open feature epic missing from %s is added to it so its board keeps one row per epic. Epics also stay in %s.", target.Name, source.Name)
		} else if succeeded > 0 {
			added, warn := addOpenEpicsToSprint(ctx, yt, target.ID, target.Name)
			result["epics_added"] = added
			if warn != "" {
				result["epic_warning"] = warn
			}
		}
	}
	if dryRun {
		if len(plans) == 0 {
			result["message"] = "No tickets match, nothing would change."
		} else {
			result["message"] = fmt.Sprintf("Preview only, nothing changed. Show these %d ticket(s) to the user and ask for confirmation. Then call again with dry_run=false and ticket_ids set to these IDs.", len(plans))
			if w, ok := result["warning"].(string); ok {
				result["message"] = result["message"].(string) + " Show this warning to the user too: " + w
			}
		}
	} else {
		result["succeeded"] = succeeded
		result["failed"] = failed
		result["message"] = fmt.Sprintf("Updated %d of %d tickets, %d failed.", succeeded, len(plans), failed)
		if needComment > 0 {
			result["comment_note"] = fmt.Sprintf("%d ticket(s) marked needs_comment kept their state. ", needComment) + commentRuleAdvice
		}
	}
	data, _ := json.Marshal(result)
	return toolOK(id, string(data))
}

// applyBulkPlan performs one ticket's changes: state first, then the sprint
// move (add to target before removing from source, so a failed add never
// leaves the ticket in no sprint). Returns the errors of each failed step.
func applyBulkPlan(ctx context.Context, yt *youtrack.Client, p bulkTicketPlan, toState string, source, target *youtrack.Sprint) []string {
	var errs []string
	if p.changeState {
		if err := yt.UpdateIssueState(ctx, p.readable, toState); err != nil {
			errs = append(errs, "state change failed: "+err.Error())
		}
	}
	if target != nil {
		if err := yt.AddIssueToSprint(ctx, target.ID, p.issue.ID); err != nil {
			errs = append(errs, fmt.Sprintf("adding to sprint %q failed: %s", target.Name, err))
		} else if stillInSource(ctx, yt, p.issue.ID, source.ID) {
			// Boards that allow a card on several sprints keep the old sprint, so
			// remove it explicitly. Boards that don't already moved it on add.
			if err := yt.RemoveIssueFromSprint(ctx, source.ID, p.issue.ID); err != nil {
				errs = append(errs, fmt.Sprintf("added to %q but removing from %q failed: %s", target.Name, source.Name, err))
			}
		}
	}
	return errs
}

// stillInSource reports whether the issue is still in the source sprint. On a
// lookup error it returns true so the removal is attempted anyway.
func stillInSource(ctx context.Context, yt *youtrack.Client, issueID, sourceID string) bool {
	sprints, err := yt.GetIssueSprints(ctx, issueID)
	if err != nil {
		return true
	}
	for _, s := range sprints {
		if s.ID == sourceID {
			return true
		}
	}
	return false
}

func upperSet(ids []string) map[string]bool {
	out := make(map[string]bool, len(ids))
	for _, s := range ids {
		if s = strings.ToUpper(strings.TrimSpace(s)); s != "" {
			out[s] = true
		}
	}
	return out
}

// finishedSprintWarning flags a target sprint that is already completed or
// whose finish date has passed, since moving open tickets there is usually a
// mistake. The move is still allowed once the user confirms.
func finishedSprintWarning(sp *youtrack.Sprint, now time.Time) string {
	switch {
	case sp.IsCompleted:
		return fmt.Sprintf("⚠️ %s is marked completed. Moving open tickets into a finished sprint is usually a mistake.", sp.Name)
	case sp.Finish > 0 && time.UnixMilli(sp.Finish).Before(now):
		return fmt.Sprintf("⚠️ %s already ended on %s. Moving open tickets into a finished sprint is usually a mistake.", sp.Name, time.UnixMilli(sp.Finish).UTC().Format("Jan 2, 2006"))
	}
	return ""
}
