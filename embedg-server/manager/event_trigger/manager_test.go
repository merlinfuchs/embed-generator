package event_triggers

import (
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func TestWithinPlan(t *testing.T) {
	all := []model.EventTrigger{
		{ID: "a", Enabled: true},
		{ID: "b", Enabled: false},
		{ID: "c", Enabled: true},
	}

	if !WithinPlan(all, "a", 1) {
		t.Error("the oldest enabled trigger should keep running")
	}
	if WithinPlan(all, "c", 1) {
		t.Error("a newer trigger past the limit should stop")
	}
	if !WithinPlan(all, "c", 2) {
		t.Error("disabled triggers shouldn't count")
	}
	if WithinPlan(all, "a", 0) {
		t.Error("a plan without event triggers covers none")
	}
}

func TestCanEnable(t *testing.T) {
	all := []model.EventTrigger{
		{ID: "a", Enabled: true},
		{ID: "b", Enabled: false},
	}

	if CanEnable(all, "b", 1) {
		t.Error("enabling past the limit should fail")
	}
	if !CanEnable(all, "b", 2) {
		t.Error("enabling within the limit should work")
	}
	if !CanEnable(all, "a", 1) {
		t.Error("an enabled trigger shouldn't count against itself")
	}
}

func TestPlanLimitReason(t *testing.T) {
	tests := map[int]string{
		0:  "Event triggers need a plan with a custom bot.",
		1:  "Your plan allows 1 event trigger.",
		10: "Your plan allows 10 event triggers.",
	}
	for max, want := range tests {
		if got := PlanLimitReason(max); got != want {
			t.Errorf("PlanLimitReason(%d) = %q, want %q", max, got, want)
		}
	}
}
