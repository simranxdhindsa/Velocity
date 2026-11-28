package handlers

import (
	"context"
	"strings"

	"github.com/dhindsa/project-management/internal/services/youtrack"
)

// ytDeletionChecker decides whether a ticket is really deleted before Day Track removes its
// entries. YouTrack's "not found" alone is not proof: it is also the answer for a project the
// token can't read, and for every call when the YouTrack address is wrong. So a ticket only
// counts as deleted when it is not found AND its project is one this token can list.
type ytDeletionChecker struct {
	client   *youtrack.Client
	projects map[string]bool // uppercase project keys; nil when the list couldn't be read
	loaded   bool
}

func newYTDeletionChecker(client *youtrack.Client) *ytDeletionChecker {
	return &ytDeletionChecker{client: client}
}

// gone reports whether issueID is confirmed deleted. Any doubt answers false.
func (c *ytDeletionChecker) gone(ctx context.Context, issueID string) bool {
	if _, err := c.client.GetIssue(ctx, issueID); err == nil || err.Error() != "YouTrack resource not found" {
		return false
	}
	if !c.loaded {
		c.loaded = true
		if projects, err := c.client.GetProjects(ctx); err == nil {
			c.projects = map[string]bool{}
			for _, p := range projects {
				if p.ShortName != "" {
					c.projects[strings.ToUpper(p.ShortName)] = true
				}
			}
		}
	}
	i := strings.LastIndex(issueID, "-")
	return i > 0 && c.projects[strings.ToUpper(issueID[:i])]
}
