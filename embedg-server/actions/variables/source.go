package variables

import (
	"context"
	"errors"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

var errNoGuildState = errors.New("guild state isn't available")

// Source fetches the guild scoped data of fields that are only read if a placeholder uses them.
type Source struct {
	ctx        context.Context
	guildState *guildstate.Provider
	// Shared by every copy, so the envs built from this source report into it.
	internalErr *error
}

func NewSource(ctx context.Context, guildState *guildstate.Provider) Source {
	return Source{ctx: ctx, guildState: guildState, internalErr: new(error)}
}

// Err returns the first failure of a lookup behind a placeholder, like Discord being
// unavailable. The placeholder itself stays as written, so this is how callers tell a failure on
// our side apart from a placeholder that doesn't resolve.
func (s Source) Err() error {
	if s.internalErr == nil {
		return nil
	}
	return *s.internalErr
}

// internal records err as a failure on our side unless it's a not found, which the placeholder
// asked for.
func (s Source) internal(err error) error {
	if err != nil && s.internalErr != nil && *s.internalErr == nil && !errors.Is(err, store.ErrNotFound) {
		*s.internalErr = err
	}
	return err
}

func (s Source) guild(guildID common.ID) (*guildstate.State, error) {
	if s.guildState == nil {
		return nil, errNoGuildState
	}

	state, err := s.guildState.Guild(s.ctx, guildID)
	return state, s.internal(err)
}

func (s Source) channel(channelID common.ID) (discord.GuildChannel, error) {
	if s.guildState == nil {
		return nil, errNoGuildState
	}

	channel, err := s.guildState.Channel(s.ctx, channelID)
	return channel, s.internal(err)
}
