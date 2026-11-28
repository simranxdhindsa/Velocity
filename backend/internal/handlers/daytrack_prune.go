package handlers

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/dhindsa/project-management/internal/services/youtrack"
)

// ytDeletionChecker decides whether a ticket is really deleted before Day Track removes its
// entries. YouTrack's "not found" alone is not proof: it is also the answer for a project the
// token can't read, and for every call when the YouTrack address is wrong. So a ticket only
// counts as deleted when it is not found AND its project is one this token can list.
type ytDeletionChecker struct {
	client   *youtrack.Client
	useCache bool
	projects map[string]bool // uppercase project keys; nil when the list couldn't be read
	loaded   bool
}

// ytSeenRecently remembers when each ticket was last seen to exist. Every page load and every
// preview refresh checks today's tickets, so without it each edit asked YouTrack once per
// ticket, twice. A ticket is only remembered as existing: a deletion is never cached.
var ytSeenRecently sync.Map // issueID -> time.Time

const ytSeenTTL = 10 * time.Minute

// newYTDeletionChecker makes a checker. useCache is for page loads; the webhook check passes
// false, since a webhook is exactly when a ticket may have just been deleted.
func newYTDeletionChecker(client *youtrack.Client, useCache bool) *ytDeletionChecker {
	return &ytDeletionChecker{client: client, useCache: useCache}
}

// gone reports whether issueID is confirmed deleted. Any doubt answers false.
func (c *ytDeletionChecker) gone(ctx context.Context, issueID string) bool {
	if c.useCache {
		if seen, ok := ytSeenRecently.Load(issueID); ok && time.Since(seen.(time.Time)) < ytSeenTTL {
			return false
		}
	}
	_, err := c.client.GetIssue(ctx, issueID)
	if err == nil {
		ytSeenRecently.Store(issueID, time.Now())
		return false
	}
	if err.Error() != "YouTrack resource not found" {
		return false
	}
	ytSeenRecently.Delete(issueID)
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
