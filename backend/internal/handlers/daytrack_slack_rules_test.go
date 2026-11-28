package handlers

import "testing"

// Real availability-channel messages against the default rules. "" means no rule fires.
func TestPickSlackRule(t *testing.T) {
	cases := []struct{ msg, want string }{
		{"signing in", "sign_in"},
		{"Signed off for the day", "sign_off"},
		{"aws 15 min", "break_start"},
		{"lunch", "break_start"},
		{"brb", "break_start"},
		{"be right back", "break_start"},
		{"going for lunch, back at 2", "break_start"},
		{"back", "break_end"},
		{"back from lunch", "break_end"},
		{"im back", "break_end"},
		{"available", "break_end"},
		{"availble", "break_end"}, // a typo still counts
		{"I'll be unavailable after 3", ""},
		{"not available today", ""},
		{"pushed the backend fix", ""},
		{"thanks for the feedback", ""},
		{"rollback done on prod", ""},
		{"new labor laws doc", ""},
	}
	rules := DefaultKeywordRules()
	for _, c := range cases {
		got := ""
		if rule, ok := pickSlackRule(stripSlackMarkup(c.msg), rules); ok {
			got = rule.RuleType
		}
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.msg, got, c.want)
		}
	}
}
