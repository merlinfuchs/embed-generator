package paddle

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
)

func sign(secret string, ts int64, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "%d:%s", ts, body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySignature(t *testing.T) {
	const secret = "pdl_ntfset_secret"
	const body = `{"event_type":"subscription.created"}`
	now := time.Unix(1_800_000_000, 0)
	ts := now.Unix()
	good := sign(secret, ts, body)

	tests := []struct {
		name    string
		header  string
		body    string
		wantErr bool
	}{
		{"valid", fmt.Sprintf("ts=%d;h1=%s", ts, good), body, false},
		{"second h1 matches while rotating", fmt.Sprintf("ts=%d;h1=%s;h1=%s", ts, sign("old", ts, body), good), body, false},
		{"wrong secret", fmt.Sprintf("ts=%d;h1=%s", ts, sign("other", ts, body)), body, true},
		{"body changed", fmt.Sprintf("ts=%d;h1=%s", ts, good), body + " ", true},
		{"too old", fmt.Sprintf("ts=%d;h1=%s", ts-600, sign(secret, ts-600, body)), body, true},
		{"from the future", fmt.Sprintf("ts=%d;h1=%s", ts+600, sign(secret, ts+600, body)), body, true},
		{"no timestamp", "h1=" + good, body, true},
		{"no signature", fmt.Sprintf("ts=%d", ts), body, true},
		{"empty", "", body, true},
		{"not hex", fmt.Sprintf("ts=%d;h1=zz", ts), body, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := VerifySignature(tt.header, []byte(tt.body), secret, now)
			if (err != nil) != tt.wantErr {
				t.Errorf("VerifySignature() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
