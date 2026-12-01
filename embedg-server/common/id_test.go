package common

import (
	"strings"
	"testing"
)

func TestInternalIDAlphabet(t *testing.T) {
	if len(internalIDAlphabet) != 62 {
		t.Fatalf("alphabet has %d symbols, want 62", len(internalIDAlphabet))
	}

	seen := make(map[rune]bool, len(internalIDAlphabet))
	for _, c := range internalIDAlphabet {
		if seen[c] {
			t.Fatalf("alphabet contains %q more than once", c)
		}
		seen[c] = true
	}

	for _, r := range []rune{'a', 'z', 'A', 'B', 'Z', '0', '9'} {
		if !seen[r] {
			t.Errorf("alphabet is missing %q", r)
		}
	}
}

func TestInternalID(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 10000; i++ {
		id := InternalID()
		if len(id) != internalIDLength {
			t.Fatalf("got ID %q with length %d, want %d", id, len(id), internalIDLength)
		}
		if strings.Trim(id, internalIDAlphabet) != "" {
			t.Fatalf("ID %q has symbols outside the alphabet", id)
		}
		if ids[id] {
			t.Fatalf("duplicate ID %q", id)
		}
		ids[id] = true
	}
}
