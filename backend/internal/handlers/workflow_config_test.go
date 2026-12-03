package handlers

import (
	"encoding/json"
	"reflect"
	"testing"
)

// The exact bodies the settings page sends. Before the fix the server read them as bare objects,
// so every save stored empty report settings and empty hotfix rules.
func TestWorkflowConfigBodiesReadWrappedKeys(t *testing.T) {
	var rc reportConfigBody
	if err := json.Unmarshal([]byte(`{"report_config":{"done_role":"dev_done","sections":["done","open"],"tracked_column_roles":["active"]}}`), &rc); err != nil {
		t.Fatal(err)
	}
	if rc.ReportConfig.DoneRole != "dev_done" || !reflect.DeepEqual(rc.ReportConfig.Sections, []string{"done", "open"}) || !reflect.DeepEqual(rc.ReportConfig.TrackedColumnRoles, []string{"active"}) {
		t.Errorf("report config lost: %+v", rc.ReportConfig)
	}
	var hr hotfixRulesBody
	if err := json.Unmarshal([]byte(`{"hotfix_rules":{"from_states":["Open"],"to_states":["Dev"],"hotfix_values":["Hotfix"]}}`), &hr); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(hr.HotfixRules.FromStates, []string{"Open"}) || !reflect.DeepEqual(hr.HotfixRules.HotfixValues, []string{"Hotfix"}) {
		t.Errorf("hotfix rules lost: %+v", hr.HotfixRules)
	}
}
