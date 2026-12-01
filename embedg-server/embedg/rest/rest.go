package rest

import (
	"context"
	"fmt"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/jellydator/ttlcache/v3"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"golang.org/x/sync/singleflight"
)

var ProxyURL string

// clientCache holds one client per token. Every client owns a member cache with a janitor
// goroutine, so building one per request leaked a goroutine each time and the cache never lived
// long enough to serve anyone. Idle tokens fall out after an hour and their client is stopped.
var (
	clientCache = newClientCache()
	clientGroup singleflight.Group
)

const (
	// One entry per custom bot that has been active in the last hour.
	clientCapacity = 1_000
	// Shared across every guild a bot is in now that a client outlives the request.
	memberCapacity = 10_000
	// Users are looked up to show who created a webhook or did something in the audit log. Names
	// and avatars rarely change, and the same bots show up in a lot of servers.
	userCapacity = 10_000
	userTTL      = time.Hour
)

func newClientCache() *ttlcache.Cache[string, *RestClient] {
	cache := ttlcache.New(
		ttlcache.WithTTL[string, *RestClient](time.Hour),
		ttlcache.WithCapacity[string, *RestClient](clientCapacity),
	)
	cache.OnEviction(func(_ context.Context, _ ttlcache.EvictionReason, item *ttlcache.Item[string, *RestClient]) {
		item.Value().Close(context.Background())
	})
	go cache.Start()
	return cache
}

// ClientForToken returns the shared client for a bot token, building one on first use. Use this for
// tokens that keep coming back, and NewRestClient with a Close for one off calls.
func ClientForToken(token string, opts ...rest.ClientConfigOpt) *RestClient {
	client, _ := common.GetOrSet(&clientGroup, token, clientCache, func() (*RestClient, error) {
		return NewRestClient(token, opts...), nil
	})
	return client
}

type RestClient struct {
	rest.Rest

	memberCache  *ttlcache.Cache[string, *discord.Member]
	userCache    *ttlcache.Cache[string, *discord.User]
	singleFlight singleflight.Group
}

func NewRestClient(token string, opts ...rest.ClientConfigOpt) *RestClient {
	// Touch on hit off: permission checks read the bot's own member on every request, so with it on
	// a guild in use would never see the bot's roles change.
	memberCache := ttlcache.New(
		ttlcache.WithTTL[string, *discord.Member](5*time.Minute),
		ttlcache.WithCapacity[string, *discord.Member](memberCapacity),
		ttlcache.WithDisableTouchOnHit[string, *discord.Member](),
	)
	go memberCache.Start()

	userCache := ttlcache.New(
		ttlcache.WithTTL[string, *discord.User](userTTL),
		ttlcache.WithCapacity[string, *discord.User](userCapacity),
		ttlcache.WithDisableTouchOnHit[string, *discord.User](),
	)
	go userCache.Start()

	if ProxyURL != "" {
		opts = append(opts, rest.WithURL(ProxyURL))
	}

	return &RestClient{
		Rest:        rest.New(rest.NewClient(token, opts...)),
		memberCache: memberCache,
		userCache:   userCache,
	}
}

func (c *RestClient) GetMember(guildID snowflake.ID, userID snowflake.ID, opts ...rest.RequestOpt) (*discord.Member, error) {
	key := memberCacheKey(guildID, userID)

	return common.GetOrSet(&c.singleFlight, key, c.memberCache, func() (*discord.Member, error) {
		member, err := c.Rest.GetMember(guildID, userID, opts...)
		if err != nil {
			return nil, err
		}
		return member, nil
	})
}

// GetUser returns nil without an error for a user Discord doesn't know, which is cached too so a
// deleted bot isn't asked for again on every page load.
func (c *RestClient) GetUser(userID snowflake.ID, opts ...rest.RequestOpt) (*discord.User, error) {
	return common.GetOrSet(&c.singleFlight, "user:"+userID.String(), c.userCache, func() (*discord.User, error) {
		user, err := c.Rest.GetUser(userID, opts...)
		if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownUser) {
			return nil, nil
		}
		return user, err
	})
}

// OnEvent drops cached members that Discord says changed. Without the members intent the member
// events may only ever arrive for the bot itself, which is the member permission checks depend on.
func (c *RestClient) OnEvent(event bot.Event) {
	switch e := event.(type) {
	case *events.GuildMemberUpdate:
		c.memberCache.Delete(memberCacheKey(e.GuildID, e.Member.User.ID))
	case *events.GuildMemberLeave:
		c.memberCache.Delete(memberCacheKey(e.GuildID, e.User.ID))
	case *events.GuildJoin:
		// A rejoin gives the bot a new managed role, and its cached member still lists the deleted one.
		c.memberCache.Delete(memberCacheKey(e.GuildID, e.Client().ApplicationID))
	case *events.GuildLeave:
		c.memberCache.Delete(memberCacheKey(e.GuildID, e.Client().ApplicationID))
	}
}

// Close stops the caches' janitor goroutines on top of what the embedded client does. A client
// that is never closed keeps those goroutines forever.
func (c *RestClient) Close(ctx context.Context) {
	c.memberCache.Stop()
	c.userCache.Stop()
	c.Rest.Close(ctx)
}

func memberCacheKey(guildID common.ID, userID common.ID) string {
	return fmt.Sprintf("%s:%s", guildID.String(), userID.String())
}
