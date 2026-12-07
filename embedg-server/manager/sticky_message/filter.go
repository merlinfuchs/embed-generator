package sticky_messages

import (
	"sync/atomic"

	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/tidwall/gjson"
)

// ChannelFilter drops the message events of channels without a sticky message before they are
// decoded. Every message sent in every guild of our shards arrives, and decoding all of them is
// what stalls the shard read loops.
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
	case gateway.EventTypeMessageUpdate, gateway.EventTypeMessageDelete, gateway.EventTypeMessageDeleteBulk:
		// Nothing uses them, and a delete would cost a query for every message deleted anywhere.
		return false
	default:
		return true
	}
}
