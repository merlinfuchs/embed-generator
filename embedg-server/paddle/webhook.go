package paddle

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

// signatureTolerance is how far the signed timestamp may be from now. Paddle's SDKs allow five
// seconds, which a slow retry or clock drift can exceed. Handling an event twice is harmless.
const signatureTolerance = 5 * time.Minute

var ErrInvalidSignature = errors.New("invalid paddle signature")

// VerifySignature checks the Paddle-Signature header, "ts=<unix>;h1=<hex>", against the raw body.
// While a secret is rotated the header carries an h1 for each one, and any of them may match.
func VerifySignature(header string, body []byte, secret string, now time.Time) error {
	var ts string
	var signatures []string
	for _, part := range strings.Split(header, ";") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch key {
		case "ts":
			ts = value
		case "h1":
			signatures = append(signatures, value)
		}
	}
	if ts == "" || len(signatures) == 0 {
		return ErrInvalidSignature
	}

	unix, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return ErrInvalidSignature
	}
	if d := now.Sub(time.Unix(unix, 0)); d > signatureTolerance || d < -signatureTolerance {
		return ErrInvalidSignature
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + ":"))
	mac.Write(body)
	expected := mac.Sum(nil)

	for _, signature := range signatures {
		got, err := hex.DecodeString(signature)
		if err == nil && hmac.Equal(got, expected) {
			return nil
		}
	}
	return ErrInvalidSignature
}
