package template

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

const MaxKVValueLength = 16 * 1024
const MaxKVKeyLength = 256

type ContextProvider interface {
	ProvideFuncs(funcs map[string]interface{})
	ProvideData(data map[string]interface{})
}

type InteractionProvider struct {
	src         Source
	interaction discord.Interaction
}

func NewInteractionProvider(src Source, interaction discord.Interaction) *InteractionProvider {
	return &InteractionProvider{
		src:         src,
		interaction: interaction,
	}
}

func (p *InteractionProvider) ProvideFuncs(funcs map[string]interface{}) {}

func (p *InteractionProvider) ProvideData(data map[string]interface{}) {
	interactionData := NewInteractionData(p.src, p.interaction)
	data["Interaction"] = interactionData
	data["User"] = interactionData.User()
	data["Member"] = interactionData.Member()

	commandData := interactionData.Command()
	if commandData != nil {
		data["Command"] = commandData
		data["Args"] = commandData.options()
	}

	guildID := p.interaction.GuildID()
	if guildID == nil {
		return
	}

	guildData := NewGuildData(p.src, *guildID, nil)
	data["Guild"] = guildData
	data["Server"] = guildData

	// The interaction payload already carries the channel, so the common case costs no fetch.
	interactionChannel, _ := p.interaction.Channel().MessageChannel.(discord.GuildChannel)
	data["Channel"] = NewChannelData(p.src, p.interaction.Channel().ID(), interactionChannel)
}

type GuildProvider struct {
	src     Source
	guildID common.ID
	guild   *discord.Guild
}

func NewGuildProvider(src Source, guildID common.ID, guild *discord.Guild) *GuildProvider {
	return &GuildProvider{
		src:     src,
		guildID: guildID,
		guild:   guild,
	}
}

func (p *GuildProvider) ProvideFuncs(funcs map[string]interface{}) {}

func (p *GuildProvider) ProvideData(data map[string]interface{}) {
	guildData := NewGuildData(p.src, p.guildID, p.guild)
	data["Guild"] = guildData
	data["Server"] = guildData
}

type ChannelProvider struct {
	src       Source
	channelID common.ID
	channel   discord.GuildChannel
}

func NewChannelProvider(src Source, channelID common.ID, channel discord.GuildChannel) *ChannelProvider {
	return &ChannelProvider{
		src:       src,
		channelID: channelID,
		channel:   channel,
	}
}

func (p *ChannelProvider) ProvideFuncs(funcs map[string]interface{}) {}

func (p *ChannelProvider) ProvideData(data map[string]interface{}) {
	data["Channel"] = NewChannelData(p.src, p.channelID, p.channel)
}

// MemberEventProvider has the member that joined a server, or the user that left it, for the
// message of an event trigger. They're .User, and .Member too while they're still in the server.
type MemberEventProvider struct {
	src     Source
	guildID common.ID
	user    discord.User
	member  *discord.Member
}

func NewMemberEventProvider(src Source, guildID common.ID, user discord.User, member *discord.Member) *MemberEventProvider {
	return &MemberEventProvider{
		src:     src,
		guildID: guildID,
		user:    user,
		member:  member,
	}
}

func (p *MemberEventProvider) ProvideFuncs(funcs map[string]interface{}) {}

func (p *MemberEventProvider) ProvideData(data map[string]interface{}) {
	if p.member == nil {
		data["User"] = NewUserData(p.user)
		return
	}

	memberData := NewMemberData(p.src, p.guildID, *p.member)
	data["User"] = memberData
	data["Member"] = memberData
}

type KVProvider struct {
	src          Source
	guildID      common.ID
	kvStore      store.KVEntryStore
	maxGuildKeys int
}

func NewKVProvider(src Source, guildID common.ID, kvStore store.KVEntryStore, maxGuildKeys int) *KVProvider {
	return &KVProvider{
		src:          src,
		guildID:      guildID,
		kvStore:      kvStore,
		maxGuildKeys: maxGuildKeys,
	}
}

func (p *KVProvider) ProvideFuncs(funcs map[string]interface{}) {
	funcs["kvSet"] = p.setKey
	funcs["kvGet"] = p.getKey
	funcs["kvIncrease"] = p.increaseKey
	funcs["kvDelete"] = p.deleteKey
	funcs["kvSearch"] = p.searchKeys
}

func (p *KVProvider) ProvideData(data map[string]interface{}) {}

func (kv *KVProvider) getKey(key string) (string, error) {
	entry, err := kv.kvStore.GetKVEntry(context.TODO(), kv.guildID, key)
	if err != nil {
		if err == store.ErrNotFound {
			return "", nil
		}
		return "", kv.src.internal(err)
	}
	return entry.Value, nil
}

func (kv *KVProvider) setKey(key string, value string) error {
	if len(key) > MaxKVKeyLength {
		return fmt.Errorf("key exceeds maximum length of %d", MaxKVKeyLength)
	}
	if len(value) > MaxKVValueLength {
		return fmt.Errorf("value exceeds maximum length of %d", MaxKVValueLength)
	}

	if err := kv.checkKeyCountLimit(); err != nil {
		return err
	}

	err := kv.kvStore.SetKVEntry(context.TODO(), model.KVEntry{
		GuildID:   kv.guildID,
		Key:       key,
		Value:     value,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})
	if err != nil {
		return kv.src.internal(err)
	}
	return nil
}

func (kv *KVProvider) increaseKey(key string, delta int) (string, error) {
	if len(key) > MaxKVKeyLength {
		return "", fmt.Errorf("key exceeds maximum length of %d", MaxKVKeyLength)
	}

	if err := kv.checkKeyCountLimit(); err != nil {
		return "", err
	}

	entry, err := kv.kvStore.IncreaseKVEntry(context.TODO(), store.KVEntryIncreaseParams{
		GuildID:   kv.guildID,
		Key:       key,
		Delta:     delta,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return "", nil
		}
		return "", kv.src.internal(err)
	}
	return entry.Value, nil
}

func (kv *KVProvider) deleteKey(key string) (string, error) {
	entry, err := kv.kvStore.DeleteKVEntry(context.TODO(), kv.guildID, key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return "", nil
		}
		return "", kv.src.internal(err)
	}
	return entry.Value, nil
}

func (kv *KVProvider) searchKeys(pattern string) (map[string]string, error) {
	entries, err := kv.kvStore.SearchKVEntries(context.TODO(), kv.guildID, pattern)
	if err != nil {
		return nil, kv.src.internal(err)
	}

	result := make(map[string]string, len(entries))
	for _, entry := range entries {
		result[entry.Key] = entry.Value
	}

	return result, nil
}

func (kv *KVProvider) checkKeyCountLimit() error {
	entryCount, err := kv.kvStore.CountKVEntries(context.TODO(), kv.guildID)
	if err != nil {
		return kv.src.internal(fmt.Errorf("failed to count KV keys: %w", err))
	}

	if int(entryCount) >= kv.maxGuildKeys {
		return fmt.Errorf("maximum number of keys reached: %d", kv.maxGuildKeys)
	}

	return nil
}

// FormProvider makes what was submitted in a form available by the key of each field, like
// {{.Form.reason}}. For a field that picks users, roles or channels that is their mentions, and
// their IDs are in {{.FormIDs.key}}, separated by spaces.
type FormProvider struct {
	values map[string]string
	ids    map[string]string
}

func NewFormProvider(values map[string]string, ids map[string]string) *FormProvider {
	return &FormProvider{values: values, ids: ids}
}

func (p *FormProvider) ProvideFuncs(funcs map[string]interface{}) {}

func (p *FormProvider) ProvideData(data map[string]interface{}) {
	data["Form"] = p.values
	data["FormIDs"] = p.ids
}

// SelectProvider makes what was picked in a user, role, mentionable or channel select of a message
// available as {{.Selected}}, the mentions, and {{.SelectedIDs}}, both separated by spaces.
type SelectProvider struct {
	mentions string
	ids      string
}

func NewSelectProvider(mentions string, ids string) *SelectProvider {
	return &SelectProvider{mentions: mentions, ids: ids}
}

func (p *SelectProvider) ProvideFuncs(funcs map[string]interface{}) {}

func (p *SelectProvider) ProvideData(data map[string]interface{}) {
	data["Selected"] = p.mentions
	data["SelectedIDs"] = p.ids
}
