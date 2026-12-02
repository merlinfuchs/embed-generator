package model

import "testing"

func TestAuditLogVisibleDays(t *testing.T) {
	// Plans configured before audit_log_days keep the days they had.
	if got := (PlanFeatures{}).AuditLogVisibleDays(); got != 7 {
		t.Errorf("free = %d, want 7", got)
	}
	if got := (PlanFeatures{IsPremium: true}).AuditLogVisibleDays(); got != 30 {
		t.Errorf("premium = %d, want 30", got)
	}
	if got := (PlanFeatures{IsPremium: true, AuditLogDays: 90}).AuditLogVisibleDays(); got != 90 {
		t.Errorf("configured = %d, want 90", got)
	}

	f := PlanFeatures{AuditLogDays: 7}
	f.Merge(PlanFeatures{IsPremium: true})
	if got := f.AuditLogVisibleDays(); got != 30 {
		t.Errorf("merged = %d, want 30", got)
	}
}
