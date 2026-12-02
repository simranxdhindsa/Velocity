package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	youtrack "github.com/dhindsa/project-management/internal/services/youtrack"
)

var editYoutrackTicketToolSchema = map[string]interface{}{
	"name": "edit_youtrack_ticket",
	"description": "Updates one or more fields of an existing YouTrack ticket. Only pass the fields you want to change — omitted fields are left untouched. " +
		"Changing type_name moves the ticket to the new type's epic (Bugs, Regressions, Enhancements for Enhancement, Feature and Task, or Hotfixes for P0 and A0) unless it is under a feature epic. " +
		"The catch-all epics are the board's fixed rows: their title, type, subsystem and state can't be changed. " +
		"Setting type_name Epic also sets Subsystem Epic, which makes it a feature epic that list_youtrack_epics picks up. It gets a board row only once it is in the sprint shown: the next create_sprint adds it, or add it to the current sprint in YouTrack.",
	"inputSchema": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"issue_id": map[string]string{
				"type":        "string",
				"description": "Readable ticket ID, e.g. ARD-123.",
			},
			"summary": map[string]string{
				"type":        "string",
				"description": "New title, without priority or subsystem. Omit to leave unchanged. Velocity keeps the title as '<Priority> <Subsystem>: <Title>' and updates that prefix when priority or subsystem changes.",
			},
			"description": map[string]string{
				"type":        "string",
				"description": "New description (markdown). Omit to leave unchanged. A 'Created by Velocity 🤖' footer on the ticket is kept automatically and can't be removed.",
			},
			"type_name": map[string]interface{}{
				"type":        "string",
				"description": "New type: Feature, Enhancement, Bug, Regression, Task or Epic. Omit to leave unchanged.",
				"enum":        guidelineTypes,
			},
			"priority": map[string]interface{}{
				"type":        "string",
				"description": "New priority, a value of the board's Priority field (never Show-stopper). Omit to leave unchanged. " + priorityMeaning,
			},
			"subsystem": map[string]string{
				"type":        "string",
				"description": "New subsystem name. Omit to leave unchanged.",
			},
			"assignee_login": map[string]string{
				"type":        "string",
				"description": "New assignee YouTrack login. Omit to leave the assignee unchanged.",
			},
			"state": map[string]string{
				"type":        "string",
				"description": "New state name, e.g. 'In Progress', 'To Do', 'Closed'. Omit to leave unchanged. On features and enhancements, YouTrack needs a comment from the mover before Dev, Mobile Done, Ready for Stage, Ready For Prod or Verified.",
			},
		},
		"required": []string{"issue_id"},
	},
}

func mcpEditYoutrackTicket(ctx context.Context, h *MCPHandler, userID string, id interface{}, args json.RawMessage) rpcResponse {
	var a struct {
		IssueID       string `json:"issue_id"`
		Summary       string `json:"summary"`
		Description   string `json:"description"`
		TypeName      string `json:"type_name"`
		Priority      string `json:"priority"`
		Subsystem     string `json:"subsystem"`
		AssigneeLogin string `json:"assignee_login"`
		State         string `json:"state"`
	}
	if err := json.Unmarshal(args, &a); err != nil || a.IssueID == "" {
		return rpcErr(id, -32602, "invalid arguments: issue_id is required")
	}
	if reason := checkType(&a.TypeName); reason != "" {
		return toolError(id, a.IssueID+" was not changed. "+reason)
	}
	ytClient := mcpYTClient(ctx, userID)
	if ytClient == nil {
		return toolError(id, "YouTrack not configured — add your YouTrack integration in Velocity → Integrations")
	}
	if a.Priority != "" {
		if reason := checkPriority(&a.Priority, boardPriorities(ctx, ytClient)); reason != "" {
			return toolError(id, a.IssueID+" was not changed. "+reason)
		}
	}
	// Only set top-level fields if the caller actually provided them;
	// omitempty on the struct handles zero values but we guard here too.
	req := youtrack.UpdateIssueRequest{}
	current, err := ytClient.GetIssue(ctx, a.IssueID)
	if err != nil {
		return toolError(id, "failed to read "+a.IssueID+" before editing: "+err.Error())
	}
	// The catch-all epics are the board's fixed rows: renaming, retyping or
	// closing one would drop every ticket under it into Uncategorized.
	if youtrack.IsFeatureEpic(*current) && isBucketEpic(*current) && (a.Summary != "" || a.TypeName != "" || a.Subsystem != "" || a.State != "") {
		return toolError(id, a.IssueID+" is the "+current.Summary+" catch-all epic, one of the board's fixed rows, so its title, type, subsystem and state can't be changed.")
	}
	// Keep the title as "<Priority> <Subsystem>: <Title>" whenever the title,
	// priority or subsystem changes. Unchanged parts come from the ticket.
	if a.Summary != "" || a.Priority != "" || a.Subsystem != "" {
		priority := a.Priority
		if priority == "" {
			priority = youtrack.GetCustomFieldValue(*current, "Priority")
		}
		oldSubsystem := youtrack.GetCustomFieldValue(*current, "Subsystem")
		subsystem := a.Subsystem
		if subsystem == "" {
			subsystem = oldSubsystem
		}
		base := a.Summary
		if base == "" {
			base = current.Summary
		}
		if title := buildTicketTitle(priority, subsystem, base, oldSubsystem); title != current.Summary {
			req.Summary = title
		}
	}
	if a.Description != "" {
		req.Description = a.Description
		// The "Created by Velocity" footer is permanent: an agent rewriting the
		// description can't drop or reword it.
		if youtrack.HasVelocityFooter(current.Description) {
			req.Description = youtrack.WithVelocityFooter(a.Description)
		}
	}
	if strings.EqualFold(strings.TrimSpace(a.TypeName), "Epic") && a.Subsystem == "" {
		a.Subsystem = "Epic" // epics are found by Subsystem Epic (see openEpics)
	}
	if a.TypeName != "" {
		req.CustomFields = append(req.CustomFields, youtrack.CustomField{
			Type:  "SingleEnumIssueCustomField",
			Name:  "Type",
			Value: map[string]string{"name": a.TypeName},
		})
	}
	if a.Priority != "" {
		req.CustomFields = append(req.CustomFields, youtrack.CustomField{
			Type:  "SingleEnumIssueCustomField",
			Name:  "Priority",
			Value: map[string]string{"name": a.Priority},
		})
	}
	if a.Subsystem != "" {
		req.CustomFields = append(req.CustomFields, youtrack.CustomField{
			Type:  "SingleOwnedIssueCustomField",
			Name:  "Subsystem",
			Value: map[string]string{"name": a.Subsystem},
		})
	}
	if a.AssigneeLogin != "" {
		req.CustomFields = append(req.CustomFields, youtrack.CustomField{
			Type:  "SingleUserIssueCustomField",
			Name:  "Assignee",
			Value: map[string]string{"login": a.AssigneeLogin},
		})
	}
	if a.State != "" {
		req.CustomFields = append(req.CustomFields, youtrack.CustomField{
			Type:  "StateIssueCustomField",
			Name:  "State",
			Value: map[string]string{"name": a.State},
		})
	}
	// A new type moves the ticket to that type's epic, unless it sits under a
	// feature epic (open or closed). Checked before saving so a missing epic stops the edit.
	var moveTo *youtrack.Issue
	parentID, parentName := youtrack.GetParent(*current)
	if a.TypeName != "" && !strings.EqualFold(strings.TrimSpace(a.TypeName), "Epic") &&
		(parentID == "" || isBucketEpic(youtrack.Issue{Summary: parentName})) {
		epics, err := openEpicsWithBuckets(ctx, ytClient)
		if err != nil {
			return toolError(id, "could not load open epics: "+err.Error())
		}
		priority := a.Priority
		if priority == "" {
			priority = youtrack.GetCustomFieldValue(*current, "Priority")
		}
		target, reason := epicFor(epics, bucketTypeFor(a.TypeName, priority), "")
		if reason != "" {
			return toolError(id, a.IssueID+" was not changed. "+reason)
		}
		if !strings.EqualFold(parentID, target.IDReadable) {
			moveTo = target
		}
	}
	issue, err := ytClient.UpdateIssue(ctx, a.IssueID, req)
	if blockedByCommentRule(err) {
		slog.InfoContext(ctx, "Ticket move stopped, a comment is needed first", "ticket", a.IssueID, "to_state", a.State)
		return toolError(id, a.IssueID+" was not changed. "+commentRuleAdvice)
	}
	if err != nil {
		return toolError(id, "failed to update "+a.IssueID+": "+err.Error())
	}
	result := fmt.Sprintf("Updated %s — %s", a.IssueID, issue.Summary)
	if moveTo != nil {
		// YouTrack keeps one parent per ticket, so this replaces the old type's epic.
		if note, ok := linkToEpic(ctx, ytClient, a.IssueID, moveTo); ok {
			result += "\n" + note
		} else {
			result = note + "\n" + result // lead with the failure so it is not missed
		}
	}
	return toolOK(id, result)
}
