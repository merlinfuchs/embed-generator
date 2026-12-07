package sticky_messages

import (
	"sync/atomic"

	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/tidwall/gjson"
)

// ChannelFilter drops the new messages of channels without a sticky message before they are
// decoded. Every message sent in every guild of our shards arrives, and decoding all of them is
// what stalls the shard read loops. Deletes are small and all kept, as the action sets of deleted
// messages are removed with them.
type ChannelFilter struct {
	channels atomic.Pointer[map[common.ID]struct{}]
}

func NewChannelFilter() *ChannelFilter {
	return &ChannelFilter{}
}

func (f *ChannelFilter) set(channels map[common.ID]struct{}) {
	f.channels.Store(&channels)
}

// Keep is a gateway.DispatchFilterFunc. It runs on the read loop of every shard for every event.
func (f *ChannelFilter) Keep(eventType gateway.EventType, data []byte) bool {
	switch eventType {
	case gateway.EventTypeMessageCreate:
		channels := f.channels.Load()
		// Most instances own no sticky message at all.
		if channels == nil || len(*channels) == 0 {
			return false
		}
		id, err := snowflake.Parse(gjson.GetBytes(data, "channel_id").String())
		if err != nil {
			return false
		}
		_, ok := (*channels)[id]
		return ok
	case gateway.EventTypeMessageUpdate:
		// Nothing uses them, and they're as big as the messages.
		return false
	default:
		return true
	}
}
