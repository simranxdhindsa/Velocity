package youtrack

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Each project has its own columns: a client for APY must not answer with ARD's.
func TestForProjectReadsThatProjectsStates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/admin/projects":
			_, _ = w.Write([]byte(`[{"id":"0-2","shortName":"ARD"},{"id":"0-3","shortName":"APY"}]`))
		case "/api/admin/projects/0-2/customFields":
			_, _ = w.Write([]byte(`[{"field":{"name":"State"},"bundle":{"values":[{"name":"Closed"}]}}]`))
		case "/api/admin/projects/0-3/customFields":
			_, _ = w.Write([]byte(`[{"field":{"name":"State"},"bundle":{"values":[{"name":"PROD"}]}}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	ard := NewClient(srv.URL, "token", "ARD")
	for _, c := range []struct {
		client *Client
		want   string
	}{{ard, "Closed"}, {ard.ForProject("APY"), "PROD"}, {ard, "Closed"}} {
		states, err := c.client.GetStates(context.Background())
		if err != nil || len(states) != 1 || states[0].Name != c.want {
			t.Errorf("%s states = %v, %v; want %s", c.client.GetProjectID(), states, err, c.want)
		}
	}
}
