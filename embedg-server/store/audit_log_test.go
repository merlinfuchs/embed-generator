package store

import (
	"testing"
	"time"
)

func TestAuditLogCursorRoundTrip(t *testing.T) {
	want := AuditLogCursor{Time: time.Date(2026, 12, 1, 9, 30, 0, 123456000, time.UTC), Kind: 2, ID: 1449000000000000000}
	got, err := ParseAuditLogCursor(want.String())
	if err != nil || !got.Time.Equal(want.Time) || got.Kind != want.Kind || got.ID != want.ID {
		t.Fatalf("ParseAuditLogCursor(%q) = %+v, %v, want %+v", want.String(), got, err, want)
	}

	for _, bad := range []string{"", "1.2", "a.b.c", "1.2.3.4", "1.99999.3"} {
		if _, err := ParseAuditLogCursor(bad); err == nil {
			t.Errorf("ParseAuditLogCursor(%q) succeeded, want an error", bad)
		}
	}
}
