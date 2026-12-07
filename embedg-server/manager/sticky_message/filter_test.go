package sticky_messages

import (
	"testing"

	"github.com/disgoorg/disgo/gateway"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

func TestChannelFilter(t *testing.T) {
	f := NewChannelFilter()
	create := []byte(`{"id":"9","referenced_message":{"channel_id":"1"},"channel_id":"2","guild_id":"3"}`)

	if f.Keep(gateway.EventTypeMessageCreate, create) {
		t.Error("kept a message before the channels were read")
	}

	f.set(map[common.ID]struct{}{2: {}})
	if !f.Keep(gateway.EventTypeMessageCreate, create) {
		t.Error("dropped a message in a sticky channel")
	}

	f.set(map[common.ID]struct{}{1: {}})
	// The channel of the message it replies to doesn't count.
	if f.Keep(gateway.EventTypeMessageCreate, create) {
		t.Error("kept a message in a channel without a sticky")
	}
	if f.Keep(gateway.EventTypeMessageCreate, []byte(`{"id":"9"}`)) {
		t.Error("kept a message without a channel")
	}

	if f.Keep(gateway.EventTypeMessageUpdate, []byte(`{"channel_id":"1"}`)) {
		t.Error("kept a message update")
	}
	// Deleted messages have their action sets removed, wherever they were.
	for _, eventType := range []gateway.EventType{gateway.EventTypeMessageDelete, gateway.EventTypeMessageDeleteBulk} {
		if !f.Keep(eventType, []byte(`{"channel_id":"5"}`)) {
			t.Errorf("dropped %s", eventType)
		}
	}
	if !f.Keep(gateway.EventTypeGuildCreate, []byte(`{"id":"3"}`)) {
		t.Error("dropped a guild event")
	}
}
